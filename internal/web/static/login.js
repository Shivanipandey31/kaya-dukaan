"use strict";

// Sign in with WhatsApp: the number gets a code, the owner sends "KAYA <code>" to Kaya from that
// phone, and this page signs in as soon as Kaya has it.

const T = {
  hi: {
    tag: "आप बोलिए,\nकाया लिखेगी।",
    perk1: "उधार, पेमेंट, स्टॉक: बस बोलकर लिखवाइए",
    perk2: "WhatsApp पर भी, ऐप पर भी, एक ही खाता",
    perk3: "रोज़ रात 9 बजे पूरा हिसाब",
    title: "लॉगिन या नई दुकान खोलिए",
    sub: "अपना WhatsApp नंबर डालिए। पहले से दुकान है तो लॉगिन होगा, नहीं तो नई दुकान बन जाएगी।",
    phoneLabel: "WhatsApp नंबर",
    send: "आगे बढ़िए",
    free: "जो WhatsApp आप रोज़ चलाते हैं, उसी से लॉगिन।",
    waitTitle: "अब काया को कोड भेजिए",
    waitSub: "नीचे का बटन दबाइए, WhatsApp खुलेगा और मैसेज लिखा मिलेगा। बस Send दबाइए।",
    openWa: "WhatsApp पर भेजिए",
    scan: "लैपटॉप पर हैं? फ़ोन से ये QR स्कैन कीजिए।",
    orSend: "या खुद भेजिए",
    toKaya: "इस नंबर पर",
    waiting: "कोड का इंतज़ार",
    again: "नया कोड लीजिए",
    doneTitle: "लॉगिन हो गया ✅",
    newTitle: "आपकी दुकान बन गई 🎉",
    newSub: "काया ने WhatsApp पर आपकी दुकान का नाम पूछा है। वहाँ जवाब दीजिए, 30 सेकंड में सेटअप हो जाएगा।",
    openShop: "दुकान खोलिए",
    doneSub: "आपकी दुकान खुल रही है…",
    badPhone: "10 अंकों का मोबाइल नंबर डालिए, जैसे 98123 45678।",
    tooMany: "बहुत सारे कोड माँगे गए। थोड़ी देर बाद कोशिश कीजिए।",
    waOff: "काया का WhatsApp अभी जुड़ा नहीं है। थोड़ी देर बाद कोशिश कीजिए।",
    expired: "कोड का समय खत्म हो गया। नया कोड लीजिए।",
    failed: "कुछ गड़बड़ हुई। फिर से कोशिश कीजिए।",
    left: (m, s) => `${m}:${String(s).padStart(2, "0")} बाकी`,
  },
  en: {
    tag: "You speak.\nKaya writes.",
    perk1: "Credit, payments, stock: just say it",
    perk2: "One khata on WhatsApp, the app and the web",
    perk3: "Your day's summary every night at 9",
    title: "Sign in or open your shop",
    sub: "Enter your WhatsApp number. Already on Kaya? You'll sign in. New? Your shop is made in the same step.",
    phoneLabel: "WhatsApp number",
    send: "Continue",
    free: "Sign in with the WhatsApp you already use.",
    waitTitle: "Now send the code to Kaya",
    waitSub: "Tap the button: WhatsApp opens with the message ready. Just press Send.",
    openWa: "Send on WhatsApp",
    scan: "On a laptop? Scan this with your phone.",
    orSend: "Or send",
    toKaya: "to",
    waiting: "Waiting for the code",
    again: "Get a new code",
    doneTitle: "Signed in ✅",
    newTitle: "Your shop is ready 🎉",
    newSub: "Kaya just asked your shop's name on WhatsApp. Answer there; setup takes 30 seconds.",
    openShop: "Open my shop",
    doneSub: "Opening your shop…",
    badPhone: "Enter a 10-digit mobile number, like 98123 45678.",
    tooMany: "Too many codes asked for. Please try again later.",
    waOff: "Kaya's WhatsApp isn't connected right now. Please try again soon.",
    expired: "The code expired. Get a new one.",
    failed: "Something went wrong. Please try again.",
    left: (m, s) => `${m}:${String(s).padStart(2, "0")} left`,
  },
};

const $ = (q) => document.querySelector(q);
const saved = (() => { try { return localStorage.getItem("kd.signinLang"); } catch { return null; } })();
let lang = saved === "hi" || saved === "en" ? saved : (navigator.language || "").toLowerCase().startsWith("en") ? "en" : "hi";
let token = null, expires = 0, pollTimer = null, tickTimer = null;

function setLang(l) {
  lang = l;
  try { localStorage.setItem("kd.signinLang", l); } catch {}
  document.documentElement.lang = l;
  document.querySelectorAll("[data-t]").forEach((el) => { el.textContent = T[l][el.dataset.t]; });
  document.querySelectorAll("#langs button").forEach((b) => b.setAttribute("aria-checked", String(b.dataset.lang === l)));
  tick();
}

function show(step) {
  for (const id of ["stepPhone", "stepWait", "stepDone"]) $("#" + id).hidden = id !== step;
}

function showErr(el, key) {
  el.textContent = T[lang][key] || T[lang].failed;
  el.hidden = false;
}

// digits keeps what was typed as a 10-digit Indian mobile, or "" when it is not one.
function digits(v) {
  let d = v.replace(/\D/g, "");
  if (d.length === 12 && d.startsWith("91")) d = d.slice(2);
  if (d.length === 11 && d.startsWith("0")) d = d.slice(1);
  return /^[6-9]\d{9}$/.test(d) ? d : "";
}

async function post(path, body) {
  const res = await fetch(path, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
  let data = null;
  try { data = await res.json(); } catch {}
  return { ok: res.ok, status: res.status, data: data || {} };
}

async function start(e) {
  e?.preventDefault();
  const err = $("#phoneErr");
  err.hidden = true;
  const phone = digits($("#phone").value);
  if (!phone) return showErr(err, "badPhone");
  $("#sendBtn").disabled = true;
  try {
    const r = await post("/api/auth/whatsapp/start", { phone, lang });
    if (!r.ok) {
      return showErr(err, { bad_phone: "badPhone", too_many: "tooMany", whatsapp_off: "waOff" }[r.data.error]);
    }
    token = r.data.token;
    expires = new Date(r.data.expires_at).getTime();
    $("#waLink").href = r.data.wa_link;
    $("#msg").textContent = r.data.message;
    $("#kaya").textContent = "+" + r.data.kaya_number;
    if (r.data.wa_qr) {
      $("#qr").src = r.data.wa_qr;
      $("#qrBox").hidden = false;
    }
    $("#waitErr").hidden = true;
    show("stepWait");
    clearInterval(tickTimer);
    tickTimer = setInterval(tick, 1000);
    tick();
    poll();
  } catch {
    showErr(err, "failed");
  } finally {
    $("#sendBtn").disabled = false;
  }
}

function tick() {
  if (!token) return;
  const ms = Math.max(0, expires - Date.now());
  $("#left").textContent = T[lang].left(Math.floor(ms / 60000), Math.floor(ms / 1000) % 60);
}

async function poll() {
  clearTimeout(pollTimer);
  if (!token) return;
  try {
    const r = await post("/api/auth/whatsapp/status", { token, client: "web", device: deviceName() });
    if (r.ok && r.data.status === "verified") {
      stop();
      try { localStorage.setItem("kd.signedIn", "1"); } catch {}
      show("stepDone");
      if (r.data.new) {
        // A new shop finishes setup on WhatsApp, so say so before opening the dashboard.
        $("#stepDone h1").textContent = T[lang].newTitle;
        $("#stepDone .sub").textContent = T[lang].newSub;
        $("#openShop").hidden = false;
        return;
      }
      setTimeout(() => location.replace("/"), 700);
      return;
    }
    if (r.ok && r.data.status === "expired") {
      stop();
      return showErr($("#waitErr"), "expired");
    }
  } catch {}
  pollTimer = setTimeout(poll, document.hidden ? 4000 : 2000);
}

function stop() {
  clearTimeout(pollTimer);
  clearInterval(tickTimer);
  token = null;
}

function deviceName() {
  const ua = navigator.userAgent;
  const browser = /Edg\//.test(ua) ? "Edge" : /Chrome\//.test(ua) ? "Chrome" : /Firefox\//.test(ua) ? "Firefox" : /Safari\//.test(ua) ? "Safari" : "Browser";
  const os = /Android/.test(ua) ? "Android" : /iPhone|iPad/.test(ua) ? "iPhone" : /Mac OS X/.test(ua) ? "Mac" : /Windows/.test(ua) ? "Windows" : /Linux/.test(ua) ? "Linux" : "";
  return os ? `${browser} on ${os}` : browser;
}

$("#phoneForm").addEventListener("submit", start);
$("#openShop").addEventListener("click", () => location.replace("/"));
$("#againBtn").addEventListener("click", () => { stop(); show("stepPhone"); $("#phone").focus(); });
$("#langs").addEventListener("click", (e) => { const b = e.target.closest("[data-lang]"); if (b) setLang(b.dataset.lang); });
document.addEventListener("visibilitychange", () => { if (!document.hidden && token) poll(); });

// Already signed in: straight to the shop.
if ((() => { try { return localStorage.getItem("kd.signedIn"); } catch { return null; } })()) {
  fetch("/api/me").then((r) => { if (r.ok) location.replace("/"); }).catch(() => {});
}
setLang(lang);
$("#phone").focus();
