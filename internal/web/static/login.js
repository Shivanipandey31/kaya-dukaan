"use strict";

// Sign in with a code Kaya sends on WhatsApp: the number, then the 6-digit code. An owner whose shop
// has no WhatsApp yet (never chatted, nothing linked) then links the WhatsApp it will chat with Kaya
// from, with a link code it sends to Kaya. Everyone else goes straight to the khata.

const T = {
  hi: {
    tag: "आप बोलिए,\nकाया लिखेगी।",
    perk1: "उधार, पेमेंट, स्टॉक: बस बोलकर लिखवाइए",
    perk2: "WhatsApp पर भी, ऐप पर भी, एक ही खाता",
    perk3: "रोज़ रात 9 बजे पूरा हिसाब",
    title: "लॉगिन या नई दुकान खोलिए",
    sub: "अपना मोबाइल नंबर डालिए। काया इस नंबर पर WhatsApp से 6 अंकों का कोड भेजेगी।",
    phoneLabel: "मोबाइल नंबर",
    send: "कोड भेजिए",
    free: "पहले से दुकान है तो लॉगिन होगा, नहीं तो नई दुकान बन जाएगी।",
    codeTitle: "कोड डालिए",
    codeSub: (p) => `काया ने WhatsApp पर +91 ${p} को 6 अंकों का कोड भेजा है।`,
    codeLabel: "6 अंकों का कोड",
    verify: "लॉगिन कीजिए",
    resend: "कोड दोबारा भेजिए",
    resendIn: (s) => `दोबारा भेजें ${s} सेकंड में`,
    change: "नंबर बदलिए",
    linkTitle: "WhatsApp पर काया से बात करें",
    linkSub: "बटन दबाइए: WhatsApp में मैसेज लिखा मिलेगा, बस Send दबाइए। फिर काया वहीं आपकी दुकान का नाम पूछेगी।",
    linkBtn: "WhatsApp पर काया से बात करें",
    linkNote: "जिस WhatsApp से दुकान चलाएँगे उसी से भेजिए: ये नंबर हो या कोई दूसरा, जैसे WhatsApp Business।",
    scan: "लैपटॉप पर हैं? फ़ोन से ये QR स्कैन कीजिए।",
    later: "बाद में, अभी दुकान खोलिए",
    doneTitle: "लॉगिन हो गया ✅",
    doneSub: "आपकी दुकान खुल रही है…",
    badPhone: "10 अंकों का मोबाइल नंबर डालिए, जैसे 98123 45678।",
    tooMany: "बहुत सारे कोड माँगे गए। थोड़ी देर बाद कोशिश कीजिए।",
    wait: "कोड अभी भेजा है। एक मिनट बाद दोबारा माँगिए।",
    busy: "काया अभी बहुत सारे कोड भेज रही है। थोड़ी देर बाद कोशिश कीजिए।",
    waOff: "काया का WhatsApp अभी जुड़ा नहीं है। थोड़ी देर बाद कोशिश कीजिए।",
    sendFailed: "WhatsApp पर कोड नहीं जा सका। एक मिनट बाद कोशिश कीजिए।",
    badCode: "6 अंकों का कोड डालिए।",
    wrongCode: (n) => `कोड गलत है। ${n} बार और कोशिश कर सकते हैं।`,
    expired: "ये कोड पुराना हो गया। नया कोड भेजिए।",
    locked: "बहुत बार गलत कोड डाला। नया कोड भेजिए।",
    failed: "कुछ गड़बड़ हुई। फिर से कोशिश कीजिए।",
  },
  en: {
    tag: "You speak.\nKaya writes.",
    perk1: "Credit, payments, stock: just say it",
    perk2: "One khata on WhatsApp, the app and the web",
    perk3: "Your day's summary every night at 9",
    title: "Sign in or open your shop",
    sub: "Enter your mobile number. Kaya will send a 6-digit code to it on WhatsApp.",
    phoneLabel: "Mobile number",
    send: "Send code",
    free: "Already on Kaya? You'll sign in. New? Your shop is made in the same step.",
    codeTitle: "Enter the code",
    codeSub: (p) => `Kaya sent a 6-digit code on WhatsApp to +91 ${p}.`,
    codeLabel: "6-digit code",
    verify: "Sign in",
    resend: "Send the code again",
    resendIn: (s) => `Send again in ${s}s`,
    change: "Change number",
    linkTitle: "Chat with Kaya on WhatsApp",
    linkSub: "Tap the button: WhatsApp opens with the message ready. Just press Send, and Kaya asks your shop's name right there.",
    linkBtn: "Chat with Kaya on WhatsApp",
    linkNote: "Send it from the WhatsApp you'll run your shop on: this number or another one, like WhatsApp Business.",
    scan: "On a laptop? Scan this with your phone.",
    later: "Later, open my shop now",
    doneTitle: "Signed in ✅",
    doneSub: "Opening your shop…",
    badPhone: "Enter a 10-digit mobile number, like 98123 45678.",
    tooMany: "Too many codes asked for. Please try again later.",
    wait: "A code was just sent. Ask again in a minute.",
    busy: "Kaya is sending a lot of codes right now. Please try again soon.",
    waOff: "Kaya's WhatsApp isn't connected right now. Please try again soon.",
    sendFailed: "The code couldn't go out on WhatsApp. Try again in a minute.",
    badCode: "Enter the 6-digit code.",
    wrongCode: (n) => `That code is wrong. ${n} more ${n === 1 ? "try" : "tries"} left.`,
    expired: "This code has expired. Get a new one.",
    locked: "Too many wrong codes. Get a new one.",
    failed: "Something went wrong. Please try again.",
  },
  kn: {
    tag: "ನೀವು ಹೇಳಿ,\nಕಾಯಾ ಬರೆಯುತ್ತಾಳೆ.",
    perk1: "ಸಾಲ, ಪಾವತಿ, ಸ್ಟಾಕ್: ಹೇಳಿದರೆ ಸಾಕು",
    perk2: "WhatsApp, ಆ್ಯಪ್, ವೆಬ್: ಎಲ್ಲೆಡೆ ಒಂದೇ ಖಾತೆ",
    perk3: "ಪ್ರತಿ ರಾತ್ರಿ 9 ಗಂಟೆಗೆ ದಿನದ ಲೆಕ್ಕ",
    title: "ಲಾಗಿನ್ ಆಗಿ ಅಥವಾ ಹೊಸ ಅಂಗಡಿ ತೆರೆಯಿರಿ",
    sub: "ನಿಮ್ಮ ಮೊಬೈಲ್ ನಂಬರ್ ಹಾಕಿ. ಕಾಯಾ ಈ ನಂಬರ್‌ಗೆ WhatsApp ನಲ್ಲಿ 6 ಅಂಕಿಯ ಕೋಡ್ ಕಳುಹಿಸುತ್ತಾಳೆ.",
    phoneLabel: "ಮೊಬೈಲ್ ನಂಬರ್",
    send: "ಕೋಡ್ ಕಳುಹಿಸಿ",
    free: "ಈಗಾಗಲೇ ಅಂಗಡಿ ಇದ್ದರೆ ಲಾಗಿನ್ ಆಗುತ್ತೀರಿ, ಇಲ್ಲದಿದ್ದರೆ ಹೊಸ ಅಂಗಡಿ ಆಗುತ್ತದೆ.",
    codeTitle: "ಕೋಡ್ ಹಾಕಿ",
    codeSub: (p) => `ಕಾಯಾ WhatsApp ನಲ್ಲಿ +91 ${p} ಗೆ 6 ಅಂಕಿಯ ಕೋಡ್ ಕಳುಹಿಸಿದ್ದಾಳೆ.`,
    codeLabel: "6 ಅಂಕಿಯ ಕೋಡ್",
    verify: "ಲಾಗಿನ್ ಆಗಿ",
    resend: "ಕೋಡ್ ಮತ್ತೆ ಕಳುಹಿಸಿ",
    resendIn: (s) => `${s} ಸೆಕೆಂಡ್ ನಂತರ ಮತ್ತೆ ಕಳುಹಿಸಿ`,
    change: "ನಂಬರ್ ಬದಲಿಸಿ",
    linkTitle: "WhatsApp ನಲ್ಲಿ ಕಾಯಾ ಜೊತೆ ಮಾತಾಡಿ",
    linkSub: "ಬಟನ್ ಒತ್ತಿ: WhatsApp ತೆರೆದು ಮೆಸೇಜ್ ಸಿದ್ಧವಾಗಿರುತ್ತದೆ. Send ಒತ್ತಿ, ಕಾಯಾ ಅಲ್ಲೇ ನಿಮ್ಮ ಅಂಗಡಿಯ ಹೆಸರು ಕೇಳುತ್ತಾಳೆ.",
    linkBtn: "WhatsApp ನಲ್ಲಿ ಕಾಯಾ ಜೊತೆ ಮಾತಾಡಿ",
    linkNote: "ಅಂಗಡಿಗೆ ಬಳಸುವ WhatsApp ನಿಂದಲೇ ಕಳುಹಿಸಿ: ಈ ನಂಬರ್ ಆಗಿರಬಹುದು ಅಥವಾ WhatsApp Business ನಂತಹ ಬೇರೆ ನಂಬರ್.",
    scan: "ಲ್ಯಾಪ್‌ಟಾಪ್‌ನಲ್ಲಿದ್ದೀರಾ? ಫೋನ್‌ನಿಂದ ಈ QR ಸ್ಕ್ಯಾನ್ ಮಾಡಿ.",
    later: "ಆಮೇಲೆ, ಈಗ ಅಂಗಡಿ ತೆರೆಯಿರಿ",
    doneTitle: "ಲಾಗಿನ್ ಆಯಿತು ✅",
    doneSub: "ನಿಮ್ಮ ಅಂಗಡಿ ತೆರೆಯುತ್ತಿದೆ…",
    badPhone: "10 ಅಂಕಿಯ ಮೊಬೈಲ್ ನಂಬರ್ ಹಾಕಿ, ಉದಾ: 98123 45678.",
    tooMany: "ತುಂಬಾ ಕೋಡ್‌ಗಳನ್ನು ಕೇಳಲಾಗಿದೆ. ಸ್ವಲ್ಪ ಸಮಯದ ನಂತರ ಪ್ರಯತ್ನಿಸಿ.",
    wait: "ಕೋಡ್ ಈಗಷ್ಟೇ ಕಳುಹಿಸಲಾಗಿದೆ. ಒಂದು ನಿಮಿಷದ ನಂತರ ಮತ್ತೆ ಕೇಳಿ.",
    busy: "ಕಾಯಾ ಈಗ ತುಂಬಾ ಕೋಡ್‌ಗಳನ್ನು ಕಳುಹಿಸುತ್ತಿದ್ದಾಳೆ. ಸ್ವಲ್ಪ ಸಮಯದ ನಂತರ ಪ್ರಯತ್ನಿಸಿ.",
    waOff: "ಕಾಯಾದ WhatsApp ಈಗ ಸಂಪರ್ಕದಲ್ಲಿಲ್ಲ. ಸ್ವಲ್ಪ ಸಮಯದ ನಂತರ ಪ್ರಯತ್ನಿಸಿ.",
    sendFailed: "WhatsApp ನಲ್ಲಿ ಕೋಡ್ ಹೋಗಲಿಲ್ಲ. ಒಂದು ನಿಮಿಷದ ನಂತರ ಪ್ರಯತ್ನಿಸಿ.",
    badCode: "6 ಅಂಕಿಯ ಕೋಡ್ ಹಾಕಿ.",
    wrongCode: (n) => `ಕೋಡ್ ತಪ್ಪಾಗಿದೆ. ಇನ್ನೂ ${n} ಬಾರಿ ಪ್ರಯತ್ನಿಸಬಹುದು.`,
    expired: "ಈ ಕೋಡ್‌ನ ಸಮಯ ಮುಗಿದಿದೆ. ಹೊಸ ಕೋಡ್ ಪಡೆಯಿರಿ.",
    locked: "ತುಂಬಾ ಬಾರಿ ತಪ್ಪು ಕೋಡ್ ಹಾಕಲಾಗಿದೆ. ಹೊಸ ಕೋಡ್ ಪಡೆಯಿರಿ.",
    failed: "ಏನೋ ತಪ್ಪಾಯಿತು. ಮತ್ತೆ ಪ್ರಯತ್ನಿಸಿ.",
  },
  ta: {
    tag: "சொல்லுங்கள்,\nகாயா எழுதுவாள்.",
    perk1: "கடன், வரவு, சரக்கு: சொன்னாலே போதும்",
    perk2: "WhatsApp, ஆப், இணையம்: எங்கும் ஒரே கணக்கு",
    perk3: "தினமும் இரவு 9 மணிக்கு அன்றைய கணக்கு",
    title: "உள்நுழையுங்கள் அல்லது புதிய கடையைத் திறங்கள்",
    sub: "உங்கள் மொபைல் எண்ணை உள்ளிடுங்கள். காயா இந்த எண்ணுக்கு WhatsApp-ல் 6 இலக்கக் குறியீட்டை அனுப்புவாள்.",
    phoneLabel: "மொபைல் எண்",
    send: "குறியீட்டை அனுப்பு",
    free: "ஏற்கனவே கடை இருந்தால் உள்நுழைவீர்கள், இல்லையெனில் புதிய கடை உருவாகும்.",
    codeTitle: "குறியீட்டை உள்ளிடுங்கள்",
    codeSub: (p) => `காயா WhatsApp-ல் +91 ${p} எண்ணுக்கு 6 இலக்கக் குறியீட்டை அனுப்பியிருக்கிறாள்.`,
    codeLabel: "6 இலக்கக் குறியீடு",
    verify: "உள்நுழையுங்கள்",
    resend: "குறியீட்டை மீண்டும் அனுப்பு",
    resendIn: (s) => `${s} விநாடிகளில் மீண்டும் அனுப்பலாம்`,
    change: "எண்ணை மாற்று",
    linkTitle: "WhatsApp-ல் காயாவிடம் பேசுங்கள்",
    linkSub: "பட்டனை அழுத்துங்கள்: செய்தி தயாராக WhatsApp திறக்கும். Send அழுத்துங்கள், காயா அங்கேயே உங்கள் கடையின் பெயரைக் கேட்பாள்.",
    linkBtn: "WhatsApp-ல் காயாவிடம் பேசுங்கள்",
    linkNote: "கடைக்குப் பயன்படுத்தும் WhatsApp-லிருந்தே அனுப்புங்கள்: இந்த எண்ணோ, WhatsApp Business போன்ற வேறு எண்ணோ.",
    scan: "லேப்டாப்பில் இருக்கிறீர்களா? போனில் இந்த QR-ஐ ஸ்கேன் செய்யுங்கள்.",
    later: "பிறகு, இப்போது கடையைத் திற",
    doneTitle: "உள்நுழைந்துவிட்டீர்கள் ✅",
    doneSub: "உங்கள் கடை திறக்கிறது…",
    badPhone: "10 இலக்க மொபைல் எண்ணை உள்ளிடுங்கள், எ.கா. 98123 45678.",
    tooMany: "பல குறியீடுகள் கேட்கப்பட்டன. சிறிது நேரம் கழித்து முயலுங்கள்.",
    wait: "குறியீடு இப்போதுதான் அனுப்பப்பட்டது. ஒரு நிமிடம் கழித்து மீண்டும் கேளுங்கள்.",
    busy: "காயா இப்போது பல குறியீடுகளை அனுப்புகிறாள். சிறிது நேரம் கழித்து முயலுங்கள்.",
    waOff: "காயாவின் WhatsApp இப்போது இணைக்கப்படவில்லை. சிறிது நேரம் கழித்து முயலுங்கள்.",
    sendFailed: "WhatsApp-ல் குறியீடு போகவில்லை. ஒரு நிமிடம் கழித்து முயலுங்கள்.",
    badCode: "6 இலக்கக் குறியீட்டை உள்ளிடுங்கள்.",
    wrongCode: (n) => `குறியீடு தவறு. இன்னும் ${n} முறை முயலலாம்.`,
    expired: "இந்தக் குறியீட்டின் நேரம் முடிந்தது. புதிய குறியீடு பெறுங்கள்.",
    locked: "பல முறை தவறான குறியீடு. புதிய குறியீடு பெறுங்கள்.",
    failed: "ஏதோ தவறு நடந்தது. மீண்டும் முயலுங்கள்.",
  },
};

const ERRORS = {
  bad_phone: "badPhone", too_many: "tooMany", wait: "wait", busy: "busy", whatsapp_off: "waOff", send_failed: "sendFailed",
  bad_code: "badCode", code_expired: "expired", too_many_tries: "locked",
};

const $ = (q) => document.querySelector(q);
const saved = (() => { try { return localStorage.getItem("kd.signinLang"); } catch { return null; } })();
const browserLang = (navigator.language || "").toLowerCase().slice(0, 2);
let lang = T[saved] ? saved : T[browserLang] ? browserLang : "hi";
let phone = "", resendAt = 0, tickTimer = null, step = "stepPhone", lastErr = {};

function setLang(l) {
  lang = l;
  try { localStorage.setItem("kd.signinLang", l); } catch {}
  document.documentElement.lang = l;
  document.querySelectorAll("[data-t]").forEach((el) => { el.textContent = T[l][el.dataset.t]; });
  document.querySelectorAll("#langs button").forEach((b) => b.setAttribute("aria-checked", String(b.dataset.lang === l)));
  if (phone) $("#codeSub").textContent = T[l].codeSub(spaced(phone));
  for (const [id, e] of Object.entries(lastErr)) showErr($(id), e.key, e.arg);
  tick();
}

function show(id) {
  step = id;
  for (const s of ["stepPhone", "stepCode", "stepLink", "stepDone"]) $("#" + s).hidden = s !== id;
}

// showErr shows a line from T, kept so a language switch shows it again in the new language.
function showErr(el, key, arg) {
  const line = T[lang][key] || T[lang].failed;
  el.textContent = typeof line === "function" ? line(arg) : line;
  el.hidden = false;
  lastErr["#" + el.id] = { key, arg };
}

function clearErr(el) {
  el.hidden = true;
  delete lastErr["#" + el.id];
}

// digits keeps what was typed as a 10-digit Indian mobile, or "" when it is not one.
function digits(v) {
  let d = v.replace(/\D/g, "");
  if (d.length === 12 && d.startsWith("91")) d = d.slice(2);
  if (d.length === 11 && d.startsWith("0")) d = d.slice(1);
  return /^[6-9]\d{9}$/.test(d) ? d : "";
}

const spaced = (p) => p.slice(0, 5) + " " + p.slice(5);

async function post(path, body) {
  const res = await fetch(path, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body || {}) });
  let data = null;
  try { data = await res.json(); } catch {}
  return { ok: res.ok, status: res.status, data: data || {} };
}

async function sendCode(e) {
  e?.preventDefault();
  const fromCode = step === "stepCode";
  const err = fromCode ? $("#codeErr") : $("#phoneErr");
  clearErr(err);
  const p = fromCode ? phone : digits($("#phone").value);
  if (!p) return showErr(err, "badPhone");
  const btn = fromCode ? $("#resendBtn") : $("#sendBtn");
  btn.disabled = true;
  try {
    const r = await post("/api/auth/otp/start", { phone: p, lang });
    if (!r.ok) {
      if (r.data.error === "wait" && r.data.retry_after) resendAt = Date.now() + r.data.retry_after * 1000;
      return showErr(err, ERRORS[r.data.error]);
    }
    phone = p;
    resendAt = Date.now() + (r.data.resend_after || 60) * 1000;
    $("#codeSub").textContent = T[lang].codeSub(spaced(phone));
    $("#code").value = "";
    clearErr($("#codeErr"));
    show("stepCode");
    $("#code").focus();
  } catch {
    showErr(err, "failed");
  } finally {
    btn.disabled = false;
    startTick();
  }
}

function startTick() {
  clearInterval(tickTimer);
  tickTimer = setInterval(tick, 1000);
  tick();
}

// tick keeps the resend button counting down to when another code may be sent.
function tick() {
  const left = Math.ceil((resendAt - Date.now()) / 1000);
  const b = $("#resendBtn");
  if (left > 0) {
    b.disabled = true;
    b.textContent = T[lang].resendIn(left);
  } else {
    b.disabled = false;
    b.textContent = T[lang].resend;
    clearInterval(tickTimer);
  }
}

async function verify(e) {
  e?.preventDefault();
  const err = $("#codeErr");
  clearErr(err);
  const code = $("#code").value.replace(/\D/g, "");
  if (code.length !== 6) return showErr(err, "badCode");
  if ($("#verifyBtn").disabled) return;
  $("#verifyBtn").disabled = true;
  try {
    const r = await post("/api/auth/otp/verify", { phone, code, client: "web", device: deviceName() });
    if (!r.ok) {
      if (r.data.error === "wrong_code") return showErr(err, "wrongCode", r.data.tries_left);
      return showErr(err, ERRORS[r.data.error]);
    }
    try { localStorage.setItem("kd.signedIn", "1"); } catch {}
    clearInterval(tickTimer);
    if (r.data.link_whatsapp) return showLink();
    show("stepDone");
    setTimeout(() => location.replace("/"), 700);
  } catch {
    showErr(err, "failed");
  } finally {
    $("#verifyBtn").disabled = false;
  }
}

// showLink is the step for a shop with no WhatsApp yet: open Kaya's chat on WhatsApp with a link code.
async function showLink() {
  show("stepLink");
  clearErr($("#linkErr"));
  try {
    const r = await post("/api/auth/whatsapp/link-code");
    if (!r.ok) return showErr($("#linkErr"), ERRORS[r.data.error]);
    $("#waLink").href = r.data.wa_link;
    $("#waLink").hidden = false;
    if (r.data.wa_qr) {
      $("#qr").src = r.data.wa_qr;
      $("#qrBox").hidden = false;
    }
  } catch {
    showErr($("#linkErr"), "failed");
  }
}

function deviceName() {
  const ua = navigator.userAgent;
  const browser = /Edg\//.test(ua) ? "Edge" : /Chrome\//.test(ua) ? "Chrome" : /Firefox\//.test(ua) ? "Firefox" : /Safari\//.test(ua) ? "Safari" : "Browser";
  const os = /Android/.test(ua) ? "Android" : /iPhone|iPad/.test(ua) ? "iPhone" : /Mac OS X/.test(ua) ? "Mac" : /Windows/.test(ua) ? "Windows" : /Linux/.test(ua) ? "Linux" : "";
  return os ? `${browser} on ${os}` : browser;
}

$("#phoneForm").addEventListener("submit", sendCode);
$("#codeForm").addEventListener("submit", verify);
$("#resendBtn").addEventListener("click", sendCode);
$("#code").addEventListener("input", (e) => {
  e.target.value = e.target.value.replace(/\D/g, "").slice(0, 6);
  if (e.target.value.length === 6) verify();
});
$("#changeBtn").addEventListener("click", () => { clearErr($("#phoneErr")); show("stepPhone"); $("#phone").focus(); });
$("#waLink").addEventListener("click", () => setTimeout(() => location.replace("/"), 1500));
$("#laterBtn").addEventListener("click", () => location.replace("/"));
$("#langs").addEventListener("click", (e) => { const b = e.target.closest("[data-lang]"); if (b) setLang(b.dataset.lang); });

// Already signed in: straight to the shop.
if ((() => { try { return localStorage.getItem("kd.signedIn"); } catch { return null; } })()) {
  fetch("/api/me").then((r) => { if (r.ok) location.replace("/"); }).catch(() => {});
}
setLang(lang);
$("#phone").focus();
