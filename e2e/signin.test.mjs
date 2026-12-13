// End-to-end checks for signing in with the code Kaya sends on WhatsApp, and for linking the
// WhatsApp a shop chats from. Kaya's WhatsApp is played by the page's requests, so no phone is needed.
// Run against a live app:  KD_URL=http://localhost:3000 npm test
import { test, before, after } from "node:test";
import assert from "node:assert/strict";
import puppeteer from "puppeteer-core";

const BASE = process.env.KD_URL || "http://localhost:3000";

// numberShops is /api/auth/shops for a faked sign-in: the number is in the one shop, with role.
const numberShops = (id, role) => ({ shops: [{ id, name: "Demo", is_demo: true, role, whatsapp_active: false, billing: { status: "trial" } }], owned: role === "owner" ? 1 : 0, max_owned: 5 });
const CHROME = process.env.CHROME_PATH || "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome";
const WAIT = 12000;
const PHONE = "9800000052";
const LINK = "https://wa.me/919800000001?text=Hi%20Kaya%20%F0%9F%99%8F%20My%20link%20code%3A%20KAYA-7Q4M2X";

let browser;
const errors = [];

before(async () => {
  browser = await puppeteer.launch({ executablePath: CHROME, headless: "new" });
});
after(async () => {
  await browser?.close();
  assert.deepEqual(errors, [], "page errors");
});

const json = (r, body, status = 200) => r.respond({ status, contentType: "application/json", body: JSON.stringify(body) });

// signinPage opens /login.html in lang with routes answering the sign-in API; it records what was posted.
async function signinPage({ lang = "en", routes = {}, width = 1280, height = 860 } = {}) {
  const ctx = await browser.createBrowserContext();
  const page = await ctx.newPage();
  await page.setViewport({ width, height });
  page.on("pageerror", (e) => errors.push(e.message));
  await page.evaluateOnNewDocument((l) => localStorage.setItem("kd.signinLang", l), lang);
  page.posted = [];
  await page.setRequestInterception(true);
  page.on("request", async (r) => {
    if (r.isInterceptResolutionHandled()) return;
    const path = new URL(r.url()).pathname;
    const handle = routes[path];
    if (handle) {
      const body = r.postData() ? JSON.parse(r.postData()) : null;
      page.posted.push({ path, body });
      const [status, out] = await handle(body);
      return json(r, out, status);
    }
    r.continue();
  });
  await page.goto(BASE + "/login.html", { waitUntil: "domcontentloaded" });
  await page.waitForSelector("#phone");
  return page;
}

const close = (page) => page.browserContext().close();
const visible = (page, sel) => page.waitForSelector(sel + ":not([hidden])", { timeout: WAIT });
const text = (page, sel) => page.$eval(sel, (e) => e.textContent);

const started = () => [200, { sent: true, phone: "91" + PHONE, expires_at: new Date(Date.now() + 600000).toISOString(), resend_after: 60 }];

test("every sign-in language has the same lines", async () => {
  const page = await signinPage();
  const gaps = await page.evaluate(() => {
    const en = Object.keys(T.en);
    const out = {};
    for (const [lang, lines] of Object.entries(T)) {
      const keys = Object.keys(lines);
      const miss = en.filter((k) => !keys.includes(k)).concat(keys.filter((k) => !en.includes(k)).map((k) => "extra " + k));
      if (miss.length) out[lang] = miss;
    }
    return out;
  });
  await close(page);
  assert.deepEqual(gaps, {});
});

test("a new number gets the code screen, a countdown, a wrong-code line and then the WhatsApp step", async () => {
  let tries = 0;
  const page = await signinPage({
    routes: {
      "/api/auth/otp/start": started,
      "/api/auth/otp/verify": (b) => (b.code === "482913" ? [200, { signed_in: true, shop_id: 9, member_id: 9, role: "owner", new: true, link_whatsapp: true }] : [400, { error: "wrong_code", tries_left: 4 - tries++ }]),
      "/api/auth/whatsapp/link-code": () => [200, { code: "KAYA-7Q4M2X", message: "Hi Kaya 🙏 My link code: KAYA-7Q4M2X", wa_link: LINK, kaya_number: "919800000001" }],
    },
  });
  await page.type("#phone", "98000 00052");
  await page.click("#sendBtn");
  await visible(page, "#stepCode");
  assert.equal(await text(page, "#codeSub"), "Kaya sent a 6-digit OTP on WhatsApp to +91 98000 00052.");
  assert.deepEqual(page.posted[0], { path: "/api/auth/otp/start", body: { phone: PHONE, lang: "en" } });
  assert.match(await text(page, "#resendBtn"), /^Send again in (60|59)s$/);
  assert.equal(await page.$eval("#resendBtn", (b) => b.disabled), true);

  await page.type("#code", "000000");
  await page.waitForFunction(() => !document.querySelector("#codeErr").hidden, { timeout: WAIT });
  assert.equal(await text(page, "#codeErr"), "That OTP is wrong. 4 more tries left.");

  await page.click("#langs [data-lang='hi']");
  assert.equal(await text(page, "#codeErr"), "OTP गलत है। 4 बार और कोशिश कर सकते हैं।");
  assert.match(await text(page, "#resendBtn"), /^दोबारा भेजें \d+ सेकंड में$/);

  await page.$eval("#code", (e) => (e.value = ""));
  await page.type("#code", "482913");
  await visible(page, "#stepLink");
  await page.waitForFunction(() => !document.querySelector("#waLink").hidden, { timeout: WAIT });
  assert.equal(await page.$eval("#waLink", (a) => a.href), LINK);
  assert.equal(await text(page, "#stepLink h1"), "WhatsApp पर काया से बात करें");
  const verify = page.posted.find((p) => p.path === "/api/auth/otp/verify" && p.body.code === "482913");
  assert.equal(verify.body.client, "web");
  assert.equal(verify.body.phone, PHONE);
  await close(page);
});

test("an owner whose shop already has WhatsApp goes straight to the shop", async () => {
  const page = await signinPage({
    routes: {
      "/api/auth/otp/start": started,
      "/api/auth/otp/verify": () => [200, { signed_in: true, shop_id: 9, member_id: 9, role: "owner", new: false, link_whatsapp: false }],
    },
  });
  await page.type("#phone", PHONE);
  await page.click("#sendBtn");
  await visible(page, "#stepCode");
  await Promise.all([page.waitForNavigation({ timeout: WAIT, waitUntil: "domcontentloaded" }), page.type("#code", "482913")]);
  assert.equal(new URL(page.url()).pathname, "/app");
  assert.equal(page.posted.some((p) => p.path === "/api/auth/whatsapp/link-code"), false);
  await close(page);
});

test("an owner signing in again whose shop has no WhatsApp yet still gets the WhatsApp step", async () => {
  const page = await signinPage({
    routes: {
      "/api/auth/otp/start": started,
      "/api/auth/otp/verify": () => [200, { signed_in: true, shop_id: 9, member_id: 9, role: "owner", new: false, link_whatsapp: true }],
      "/api/auth/whatsapp/link-code": () => [200, { code: "KAYA-7Q4M2X", wa_link: LINK, kaya_number: "919800000001" }],
    },
  });
  await page.type("#phone", PHONE);
  await page.click("#sendBtn");
  await visible(page, "#stepCode");
  await page.type("#code", "482913");
  await visible(page, "#stepLink");
  await page.waitForFunction(() => !document.querySelector("#waLink").hidden, { timeout: WAIT });
  assert.equal(await page.$eval("#waLink", (a) => a.href), LINK);
  await close(page);
});

test("errors read in the chosen language, and change number goes back", async () => {
  const page = await signinPage({
    lang: "hi",
    routes: { "/api/auth/otp/start": () => [503, { error: "whatsapp_off", message: "x" }] },
  });
  await page.type("#phone", "12345");
  await page.click("#sendBtn");
  assert.equal(await text(page, "#phoneErr"), "10 अंकों का मोबाइल नंबर डालिए, जैसे 98123 45678।");
  assert.equal(page.posted.length, 0);
  await page.$eval("#phone", (e) => (e.value = ""));
  await page.type("#phone", PHONE);
  await page.click("#sendBtn");
  await page.waitForFunction(() => document.querySelector("#phoneErr").textContent.includes("WhatsApp"), { timeout: WAIT });
  assert.equal(await text(page, "#phoneErr"), "काया का WhatsApp अभी जुड़ा नहीं है। थोड़ी देर बाद कोशिश कीजिए।");
  for (const [lang, want] of [["kn", "ಕಾಯಾದ WhatsApp"], ["ta", "காயாவின் WhatsApp"], ["en", "Kaya's WhatsApp isn't connected"]]) {
    await page.click(`#langs [data-lang='${lang}']`);
    assert.ok((await text(page, "#phoneErr")).startsWith(want), lang);
  }
  await close(page);

  const again = await signinPage({ routes: { "/api/auth/otp/start": started, "/api/auth/otp/verify": () => [410, { error: "code_expired" }] } });
  await again.type("#phone", PHONE);
  await again.click("#sendBtn");
  await visible(again, "#stepCode");
  await again.type("#code", "111111");
  await again.waitForFunction(() => !document.querySelector("#codeErr").hidden, { timeout: WAIT });
  assert.equal(await text(again, "#codeErr"), "This OTP has expired. Get a new one.");
  await again.click("#changeBtn");
  await visible(again, "#stepPhone");
  assert.equal(await again.$eval("#phone", (e) => e.value), PHONE);
  await close(again);
});

test("resend waits for the countdown, then asks for a new code", async () => {
  const page = await signinPage({ routes: { "/api/auth/otp/start": () => [200, { sent: true, phone: "91" + PHONE, resend_after: 1 }] } });
  await page.type("#phone", PHONE);
  await page.click("#sendBtn");
  await visible(page, "#stepCode");
  await page.waitForFunction(() => !document.querySelector("#resendBtn").disabled, { timeout: WAIT });
  assert.equal(await text(page, "#resendBtn"), "Send the OTP again");
  await page.click("#resendBtn");
  await page.waitForFunction(() => document.querySelector("#resendBtn").disabled, { timeout: WAIT });
  assert.equal(page.posted.filter((p) => p.path === "/api/auth/otp/start").length, 2);
  await close(page);
});

/* ---------- the dashboard's WhatsApp link ---------- */

async function dashboard(me, extra = {}) {
  const ctx = await browser.createBrowserContext();
  const page = await ctx.newPage();
  await page.setViewport({ width: 1280, height: 860 });
  page.on("pageerror", (e) => errors.push(e.message));
  await page.evaluateOnNewDocument(() => { localStorage.setItem("kd.signedIn", "1"); localStorage.setItem("kd.lang", "en-IN"); });
  const shops = await (await fetch(BASE + "/api/shops")).json();
  const demo = shops.find((s) => s.is_demo).id;
  page.calls = [];
  await page.setRequestInterception(true);
  page.on("request", async (r) => {
    if (r.isInterceptResolutionHandled()) return;
    const path = new URL(r.url()).pathname;
    if (path === "/api/me") return json(r, { shop_id: demo, member_id: 1, session_id: 1, shop_name: "Demo", lang: "en", onboarded: true, whatsapp_chatted: false, whatsapp_linked: "", ...me });
    if (path === "/api/auth/sessions") return json(r, []);
    if (path === "/api/auth/shops") return json(r, numberShops(demo, me.role || "owner"));
    if (extra[path]) {
      page.calls.push(r.method() + " " + path);
      const [status, out] = extra[path](r);
      return status === 204 ? r.respond({ status }) : json(r, out, status);
    }
    r.continue();
  });
  await page.goto(BASE + "/app", { waitUntil: "domcontentloaded" });
  await page.waitForFunction(() => !document.body.classList.contains("booting"), { timeout: WAIT, polling: 100 });
  return page;
}

test("the owner opens Kaya's chat with a link code from the menu; a helper has no such item", async () => {
  const page = await dashboard({ role: "owner" }, {
    "/api/auth/whatsapp/link-code": () => [200, { code: "KAYA-7Q4M2X", wa_link: LINK, kaya_number: "919800000001" }],
  });
  assert.equal(await page.$eval("#waChatItem", (b) => b.hidden), false);
  await page.click("#menuBtn");
  await page.$eval("#waChatItem", (b) => b.click());
  await visible(page, "#waChatPop");
  assert.equal(await page.$eval("#waChatPop .wa-go", (a) => a.href), LINK);
  assert.deepEqual(page.calls, ["POST /api/auth/whatsapp/link-code"]);
  await close(page);

  const helper = await dashboard({ role: "helper" });
  assert.equal(await helper.$eval("#waChatItem", (b) => b.hidden), true);
  await close(helper);
});

test("the owner sees the linked WhatsApp in the devices box and can unlink it", async () => {
  const me = { role: "owner", whatsapp_linked: "0061" };
  const page = await dashboard(me, { "/api/auth/whatsapp/link": () => ((me.whatsapp_linked = ""), [204]) });
  const native = [];
  page.on("dialog", (d) => (native.push(d.message()), d.dismiss()));
  await page.click("#menuBtn");
  await page.$eval("#devicesItem", (b) => b.click());
  await visible(page, "#devicesPop");
  await page.waitForSelector("#devicesPop [data-unlink]", { timeout: WAIT });
  assert.ok((await text(page, "#devicesPop")).includes("Shop WhatsApp: …0061"));
  await page.$eval("#devicesPop [data-unlink]", (b) => b.click());
  await visible(page, "#askBack");
  await page.click("#askYes");
  await page.waitForFunction(() => !document.querySelector("#devicesPop [data-unlink]"), { timeout: WAIT });
  assert.deepEqual(page.calls, ["DELETE /api/auth/whatsapp/link"]);
  assert.deepEqual(native, [], "the browser's own dialog showed");
  await close(page);
});

test("log out asks in Kaya's own popup: Esc, the backdrop and Cancel keep the session, Log out ends it", async () => {
  const page = await dashboard({ role: "owner" }, { "/api/auth/logout": () => [204] });
  const native = [];
  page.on("dialog", (d) => (native.push(d.message()), d.dismiss()));
  const askLogout = async () => {
    await page.click("#menuBtn");
    await page.$eval("#logoutItem", (b) => b.click());
    await visible(page, "#askBack");
  };
  const hidden = () => page.waitForFunction(() => document.querySelector("#askBack").hidden, { timeout: WAIT });

  await askLogout();
  assert.equal(await text(page, "#askTitle"), "Log out of Kaya on this device?");
  assert.equal(await text(page, "#askText"), "To sign in again, Kaya will send an OTP to your WhatsApp.");
  assert.equal(await text(page, "#askYes"), "Log out");
  assert.equal(await page.evaluate(() => document.activeElement.id), "askNo");
  await page.keyboard.press("Tab");
  assert.equal(await page.evaluate(() => document.activeElement.id), "askYes");
  await page.keyboard.press("Tab");
  assert.equal(await page.evaluate(() => document.activeElement.id), "askNo");
  await page.keyboard.press("Escape");
  await hidden();
  assert.equal(await page.evaluate(() => document.activeElement.id), "menuBtn");

  await askLogout();
  await page.mouse.click(5, 5);
  await hidden();
  await askLogout();
  await page.click("#askNo");
  await hidden();
  assert.deepEqual(page.calls, [], "logged out without a yes");

  await page.click("#langs [data-lang='hi-IN']");
  await askLogout();
  assert.equal(await text(page, "#askTitle"), "इस डिवाइस से लॉग आउट करें?");
  assert.equal(await text(page, "#askNo"), "रद्द करें");
  await Promise.all([page.waitForNavigation({ timeout: WAIT, waitUntil: "domcontentloaded" }), page.click("#askYes")]);
  assert.deepEqual(page.calls, ["POST /api/auth/logout"]);
  assert.deepEqual(native, [], "the browser's own dialog showed");
  await close(page);
});

test("the logout popup fits a 320px screen", async () => {
  const page = await dashboard({ role: "owner" });
  await page.setViewport({ width: 320, height: 640 });
  await page.click("#menuBtn");
  await page.$eval("#logoutItem", (b) => b.click());
  await visible(page, "#askBack");
  const box = await page.$eval("#askBack .ask", (e) => { const r = e.getBoundingClientRect(); return { left: r.left, right: r.right }; });
  assert.ok(box.left >= 0 && box.right <= 320, JSON.stringify(box));
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= 320), true);
  await close(page);
});
