// End-to-end checks for one sign-in across a number's shops: the "which shop?" screen, the switcher
// at the top, adding a shop, and owner-only items following the role in the open shop.
// Shops and sessions are made in the database, so it needs KD_DB_EXEC (see the README's Tests).
// Run against a live app:  KD_URL=http://localhost:3000 KD_DB_EXEC=... npm test
import { test, before, after } from "node:test";
import assert from "node:assert/strict";
import { createHash, randomBytes } from "node:crypto";
import { execSync } from "node:child_process";
import puppeteer from "puppeteer-core";

const BASE = process.env.KD_URL || "http://localhost:3000";
const CHROME = process.env.CHROME_PATH || "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome";
const DB_EXEC = process.env.KD_DB_EXEC || "";
const WAIT = 12000;
const skip = !DB_EXEC && "set KD_DB_EXEC to make shops and sessions";

// Made-up numbers only; every shop these tests make is owned by one of them.
const NUMBER = "919800000070";
const OTHER = "919800000071";

let browser;
const errors = [];

before(async () => {
  if (skip) return;
  browser = await puppeteer.launch({ executablePath: CHROME, headless: "new" });
});
after(async () => {
  await browser?.close();
  if (!skip) clean();
  assert.deepEqual(errors, [], "page errors");
});

const q = (v) => "'" + String(v).replaceAll("'", "''") + "'";
const sql = (input) => execSync(DB_EXEC, { input, encoding: "utf8", stdio: ["pipe", "pipe", "inherit"] });
const clean = () => sql(`DELETE FROM shops WHERE phone IN (${q(NUMBER)}, ${q(OTHER)});`);

// shop makes a set-up shop owned by owner, and adds NUMBER to it as a helper when role is helper.
function shop(name, { owner = NUMBER, role = "owner", lang = "hi", active = 0, suspended = false } = {}) {
  const paid = suspended ? "now() - interval '60 days'" : "now() + interval '30 days'";
  const id = Number(sql(`WITH s AS (INSERT INTO shops (name, owner_name, phone, lang, onboarded, paid_until, plan)
      VALUES (${q(name)}, 'Demo ji', ${q(owner)}, ${q(lang)}, TRUE, ${paid}, 'trial') RETURNING id)
    INSERT INTO shop_members (shop_id, phone, role, active_at) SELECT id, ${q(owner)}, 'owner', now() + make_interval(secs => ${active}) FROM s RETURNING shop_id;`).match(/\d+/)[0]);
  if (role === "helper") sql(`INSERT INTO shop_members (shop_id, phone, role, active_at) VALUES (${id}, ${q(NUMBER)}, 'helper', now() + make_interval(secs => ${active}));`);
  return id;
}

// signIn keeps a website session for NUMBER, as a verified OTP does, signed in to shopID.
function signIn(shopID) {
  const token = randomBytes(32).toString("base64url");
  const hash = createHash("sha256").update("kaya-session:" + token).digest("hex");
  sql(`INSERT INTO sessions (shop_id, member_id, token_hash, phone, client, device, expires_at)
    SELECT ${shopID}, id, ${q(hash)}, ${q(NUMBER)}, 'web', 'test', now() + interval '1 day' FROM shop_members
    WHERE shop_id = ${shopID} AND phone = ${q(NUMBER)} AND removed_at IS NULL;`);
  return token;
}

async function openApp(token, { ctx, lang = "hi-IN", width = 1280, height = 860 } = {}) {
  ctx = ctx || (await browser.createBrowserContext());
  const page = await ctx.newPage();
  await page.setViewport({ width, height });
  page.on("pageerror", (e) => errors.push(e.message));
  await page.evaluateOnNewDocument((l) => {
    localStorage.setItem("kd.lang", l);
    localStorage.setItem("kd.signedIn", "1");
  }, lang);
  await page.setCookie({ name: "kd_session", value: token, url: BASE, httpOnly: true });
  await page.goto(BASE + "/app", { waitUntil: "domcontentloaded" });
  return page;
}

// shopOpen waits for the page to show shop name, with the live stream open and its fade-in done,
// so the page is past starting up and a click lands where it aims.
const shopOpen = (page, name) =>
  page.waitForFunction((n) => !document.body.classList.contains("booting") && document.getAnimations().every((a) => a.playState !== "running") && typeof opened !== "undefined" && opened > 0 && document.querySelector("#shopBtnName").textContent === n && document.querySelector("#shopName").textContent.length > 0, { timeout: WAIT, polling: 100 }, name);
const visible = (page, sel) => page.$eval(sel, (el) => !el.hidden && el.offsetParent !== null);
const mine = (page) => page.evaluate(() => fetch("/api/auth/shops").then((r) => r.json()));

test("a number with one shop opens it without asking", { skip }, async () => {
  clean();
  const a = shop("Demo Asha Stores");
  const page = await openApp(signIn(a));
  await shopOpen(page, "Demo Asha Stores");
  assert.equal(await page.$eval("#pickBack", (el) => el.hidden), true);
  assert.equal(await visible(page, "#shopSelect"), false, "a signed-in number has no list of every shop");
  await page.browserContext().close();
});

test("several shops: pick one, see its role, and the device opens it directly next time", { skip }, async () => {
  clean();
  const a = shop("Demo Asha Stores", { active: 10 });
  shop("Demo Mehta Kirana", { owner: OTHER, role: "helper" });
  const ctx = await browser.createBrowserContext();
  const page = await openApp(signIn(a), { ctx });
  await page.waitForSelector("#pickBack:not([hidden]) .shop-item", { timeout: WAIT });
  const items = await page.$$eval("#pickList .shop-item", (bs) => bs.map((b) => b.textContent));
  assert.equal(items.length, 2);
  assert.match(items[0], /Demo Asha Stores.*मालिक.*WhatsApp पर खुली/);
  assert.match(items[1], /Demo Mehta Kirana.*हेल्पर/);
  assert.doesNotMatch(items[1], /WhatsApp पर खुली/);

  await page.click('#pickList .shop-item:nth-child(2)');
  await shopOpen(page, "Demo Mehta Kirana");
  assert.equal(await page.$eval("#pickBack", (el) => el.hidden), true);
  // Owner-only items follow the role in the open shop: a helper here.
  for (const sel of ["#waChatItem", '[data-act="summary"]']) assert.equal(await page.$eval(sel, (el) => el.hidden), true, sel);
  assert.equal(await page.$eval("#addShopItem", (el) => el.hidden), false);

  const again = await ctx.newPage();
  await again.setViewport({ width: 1280, height: 860 });
  again.on("pageerror", (e) => errors.push(e.message));
  await again.goto(BASE + "/app", { waitUntil: "domcontentloaded" });
  await shopOpen(again, "Demo Mehta Kirana");
  assert.equal(await again.$eval("#pickBack", (el) => el.hidden), true, "the remembered shop opens without the picker");
  await ctx.close();
});

test("the shop name at the top switches shops without moving WhatsApp", { skip }, async () => {
  clean();
  const a = shop("Demo Asha Stores", { active: 10, lang: "en" });
  const b = shop("Demo Mehta Kirana", { owner: OTHER, role: "helper" });
  const page = await openApp(signIn(a), { lang: "en-IN" });
  await page.waitForSelector("#pickBack:not([hidden])", { timeout: WAIT });
  await page.click(`#pickList [data-shop="${b}"]`);
  await shopOpen(page, "Demo Mehta Kirana");

  await page.click("#shopBtn");
  await page.waitForSelector("#shopPop:not([hidden]) .shop-item", { timeout: WAIT });
  const pop = await page.$$eval("#shopPop button", (bs) => bs.map((b) => b.textContent.trim()));
  assert.equal(pop.length, 3);
  assert.match(pop[1], /Demo Mehta Kirana/);
  assert.equal(pop[2], "➕ Add a new shop");
  assert.equal(await page.$eval(`#shopPop [data-shop="${b}"]`, (el) => el.getAttribute("aria-current")), "true");

  await page.click(`#shopPop [data-shop="${a}"]`);
  await shopOpen(page, "Demo Asha Stores");
  assert.equal(await page.$eval("#shopPop", (el) => el.hidden), true);
  await page.waitForFunction(() => !document.querySelector("#waChatItem").hidden, { timeout: WAIT, polling: 100 });
  const list = await mine(page);
  assert.equal(list.shops.find((s) => s.id === a).whatsapp_active, true, "WhatsApp stays in the shop it was in");
  await page.browserContext().close();
});

test("adding a shop: closing makes nothing, a name makes it and opens it, a sixth is refused", { skip }, async () => {
  clean();
  const a = shop("Demo Asha Stores", { active: 10 });
  const page = await openApp(signIn(a));
  await shopOpen(page, "Demo Asha Stores");

  const openPopup = async () => {
    await page.click("#menuBtn");
    await page.click("#addShopItem");
    await page.waitForSelector("#addBack:not([hidden])", { timeout: WAIT });
  };
  await openPopup();
  assert.equal(await page.$eval("#addTitle", (el) => el.textContent), "नई दुकान जोड़ें");
  assert.equal(await page.$eval("#addYes", (el) => el.textContent), "दुकान बनाओ");
  await page.type("#addName", "Demo Rakh Do");
  await page.click("#addNo");
  assert.equal(await page.$eval("#addBack", (el) => el.hidden), true);
  await openPopup();
  await page.keyboard.press("Escape");
  assert.equal(await page.$eval("#addBack", (el) => el.hidden), true);
  assert.equal((await mine(page)).shops.length, 1, "closing the popup made a shop");

  await openPopup();
  assert.equal(await page.$eval("#addName", (el) => el.value), "", "the popup starts empty");
  await page.click("#addYes");
  assert.equal(await page.$eval("#addErr", (el) => el.textContent), "दुकान का नाम लिखिए।");
  await page.type("#addName", "Demo Balaji Kirana");
  await page.click("#addYes");
  await shopOpen(page, "Demo Balaji Kirana");
  assert.equal(await page.$eval("#addBack", (el) => el.hidden), true);
  assert.match(await page.$eval("#toast", (el) => el.textContent), /नई दुकान Demo Balaji Kirana बन गई/);
  assert.equal(await page.$$eval("#customers [data-cust]", (els) => els.length), 0, "the new shop's khata is empty");
  const list = await mine(page);
  assert.equal(list.shops.length, 2);
  assert.equal(list.shops.find((s) => s.id === a).whatsapp_active, true, "adding a shop does not move WhatsApp");

  for (const n of ["Demo Shop Three", "Demo Shop Four", "Demo Shop Five"]) shop(n);
  await openPopup();
  await page.type("#addName", "Demo Shop Six");
  await page.click("#addYes");
  await page.waitForFunction(() => !document.querySelector("#addErr").hidden, { timeout: WAIT });
  assert.equal(await page.$eval("#addErr", (el) => el.textContent), "5 से ज़्यादा दुकानें नहीं जोड़ सकते।");
  assert.equal((await mine(page)).shops.length, 5);
  await page.click("#addNo");

  // The next sign-in on this device asks which shop.
  await page.click("#menuBtn");
  await page.click("#logoutItem");
  await page.click("#askYes");
  await page.waitForFunction(() => location.pathname !== "/app" || localStorage.getItem("kd.shop") === "", { timeout: WAIT });
  assert.equal(await page.evaluate(() => localStorage.getItem("kd.shop")), "");
  await page.browserContext().close();
});

test("taken out of the open shop, the page moves to the number's other shop", { skip }, async () => {
  clean();
  const a = shop("Demo Asha Stores", { active: 10 });
  const b = shop("Demo Mehta Kirana", { owner: OTHER, role: "helper" });
  const page = await openApp(signIn(a));
  await page.waitForSelector("#pickBack:not([hidden])", { timeout: WAIT });
  await page.click(`#pickList [data-shop="${b}"]`);
  await shopOpen(page, "Demo Mehta Kirana");
  sql(`UPDATE shop_members SET removed_at = now() WHERE shop_id = ${b} AND phone = ${q(NUMBER)};`);
  await page.evaluate(() => document.dispatchEvent(new Event("visibilitychange")));
  await shopOpen(page, "Demo Asha Stores");
  assert.match(await page.$eval("#toast", (el) => el.textContent), /अब आप उस दुकान में नहीं हैं/);
  await page.browserContext().close();
});

test("the picker, the switcher and the popup fit a 320px phone", { skip }, async () => {
  clean();
  const a = shop("Demo Shree Ganesh General and Kirana Store", { active: 10 });
  shop("Demo Mehta Kirana", { owner: OTHER, role: "helper", suspended: true });
  const page = await openApp(signIn(a), { width: 320, height: 640 });
  await page.waitForSelector("#pickBack:not([hidden]) .shop-item", { timeout: WAIT });
  const wide = () => page.evaluate(() => document.documentElement.scrollWidth);
  assert.ok((await wide()) <= 320, "the picker scrolls sideways");
  assert.match(await page.$eval("#pickList .shop-item:nth-child(2)", (el) => el.textContent), /बंद है/);
  await page.click("#pickList .shop-item:nth-child(1)");
  await shopOpen(page, "Demo Shree Ganesh General and Kirana Store");
  await page.click("#shopBtn");
  await page.waitForSelector("#shopPop:not([hidden])", { timeout: WAIT });
  const box = await page.$eval("#shopPop", (el) => { const r = el.getBoundingClientRect(); return [r.left, r.right]; });
  assert.ok(box[0] >= 0 && box[1] <= 320, `the switcher is off screen: ${box}`);
  await page.click("[data-addshop]");
  await page.waitForSelector("#addBack:not([hidden])", { timeout: WAIT });
  const form = await page.$eval("#addForm", (el) => { const r = el.getBoundingClientRect(); return [r.left, r.right]; });
  assert.ok(form[0] >= 0 && form[1] <= 320, `the popup is off screen: ${form}`);
  assert.ok((await wide()) <= 320);
  await page.browserContext().close();
});
