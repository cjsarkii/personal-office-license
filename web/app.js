// 카드 하단 기능 소개 문구 (가격·재고는 DB에서 실시간으로 받아옴)
const PRODUCT_FEATURES = {
  "WORD-STD": ["문서 작성 · PDF 내보내기", "개인용 정품 라이선스", "기본 서식 템플릿 50종"],
  "WORD-PRO": ["고급 문서 비교 · 변경 추적", "맞춤법 · 문체 자동 교정", "업무용 고급 템플릿 200종"],
  "WORD-ENT": ["문서 DRM 암호화 · 워터마크", "전자결재 양식 · 매크로 지원", "기업 전용 감사 이력 관리"],
  "CELL-STD": ["기본 수식 · 차트 작성", "CSV · XLSX 호환 지원", "개인용 재무 서식 제공"],
  "CELL-PRO": ["피벗 테이블 · 고급 데이터 분석", "대용량 시트 고속 처리", "자동화 매크로 편집기"],
  "CELL-ENT": ["외부 DB 연동 · 실시간 집계", "시트 권한 제어 · 암호화", "기업용 감사 로그 지원"],
  "POINT-STD": ["슬라이드 제작 · PDF 변환", "기본 테마 40종 제공", "발표자 노트 모드"],
  "POINT-PRO": ["고급 화면 전환 · 애니메이션", "영상 내보내기(Full HD)", "디자이너 추천 레이아웃"],
  "POINT-ENT": ["브랜드 디자인 시스템 고정", "발표 파일 DRM 보호", "기업 전용 협업 템플릿"]
};

const FAMILY_LABELS = {
  WORD: "퍼스널워드 (WORD)",
  CELL: "퍼스널셀 (CELL)",
  POINT: "퍼스널포인트 (POINT)"
};

const TIER_LABELS = {
  STD: "스탠다드 (STD)",
  PRO: "프로 (PRO)",
  ENT: "엔터프라이즈 (ENT)"
};

const MOBILE_TIER_LABELS = {
  STD: "스탠다드",
  PRO: "프로",
  ENT: "엔터프라이즈"
};

const STATUS_LABELS = {
  UNUSED: "미사용 (UNUSED)",
  ACTIVATED: "인증 완료 (ACTIVATED)",
  REVOKED: "환불 회수 (REVOKED)"
};

const CHARGE_MIN_AMOUNT = 1000;
const CHARGE_MAX_AMOUNT = 1000000;
const CHARGE_UNIT_AMOUNT = 1000;
const WALLET_MAX_BALANCE = 100000000;

const state = {
  user: null,
  activeTab: "home",
  selectedFamily: "WORD",
  selectedTier: "STD",
  products: [],
  productsError: "",
  balance: 0,
  myKeys: [],
  ordersError: "",
  activatedProduct: null,
  pendingChargeAmount: 0
};

function closeAlertModal() {
  document.getElementById("alertModal").classList.add("hidden");
}

function showToast(message, type = "") {
  const modal = document.getElementById("alertModal");
  const card = document.getElementById("alertModalCard");
  const title = document.getElementById("alertModalTitle");
  const msgEl = document.getElementById("alertModalMessage");
  const confirmBtn = document.getElementById("alertModalConfirmBtn");

  card.className = "modal-card" + (type ? " " + type : "");
  title.textContent = type === "error" ? "안내" : type === "success" ? "완료" : "알림";
  msgEl.textContent = message;
  modal.classList.remove("hidden");

  // 폼 제출 시 누른 Enter 키가 바로 팝업을 닫지 않도록 한 박자 뒤에 포커스 이동
  setTimeout(() => confirmBtn.focus(), 0);
}

function openLookupModal(data) {
  document.getElementById("lookupResFamily").textContent = FAMILY_LABELS[data.product_family] || data.product_family || "-";
  document.getElementById("lookupResTier").textContent = TIER_LABELS[data.tier] || data.tier || "-";
  document.getElementById("lookupResOwner").textContent = data.owner_name || "-";

  const statusEl = document.getElementById("lookupResStatus");
  statusEl.textContent = STATUS_LABELS[data.status] || data.status || "-";
  statusEl.className = "status-badge " + (data.status || "");

  document.getElementById("lookupModal").classList.remove("hidden");
  // Enter 키로 조회한 직후 확인 버튼이 바로 눌리지 않도록 한 박자 뒤에 포커스 이동
  setTimeout(() => document.getElementById("lookupModalConfirmBtn").focus(), 0);
}

function closeLookupModal() {
  const modal = document.getElementById("lookupModal");
  if (modal.classList.contains("hidden")) return;

  modal.classList.add("hidden");
  document.getElementById("lookupKeyInput").value = "";
  document.getElementById("lookupResFamily").textContent = "-";
  document.getElementById("lookupResTier").textContent = "-";
  document.getElementById("lookupResOwner").textContent = "-";
  const statusEl = document.getElementById("lookupResStatus");
  statusEl.textContent = "-";
  statusEl.className = "status-badge";
}
function parseChargeInputValue(rawValue) {
  const digits = String(rawValue || "").replace(/\D/g, "");
  if (!digits) return 0;
  return Number(digits);
}

function formatChargeInputValue(rawValue) {
  const digits = String(rawValue || "").replace(/\D/g, "").slice(0, 9);
  if (!digits) return "";
  const normalized = digits.replace(/^0+(?=\d)/, "");
  return Number(normalized).toLocaleString("ko-KR");
}

function syncQuickChargeButtons(amount) {
  document.querySelectorAll(".charge-quick-btn").forEach((btn) => {
    btn.classList.toggle("active", Number(btn.dataset.quickCharge) === amount);
  });
}

function openChargeModal() {
  state.pendingChargeAmount = 0;
  document.getElementById("chargeCurrentBalance").textContent = formatWon(state.balance);
  const input = document.getElementById("chargeAmountInput");
  input.value = "";
  syncQuickChargeButtons(0);
  document.getElementById("chargeConfirmModal").classList.add("hidden");
  document.getElementById("chargeModal").classList.remove("hidden");
  setTimeout(() => input.focus(), 0);
}

function closeChargeModal() {
  state.pendingChargeAmount = 0;
  document.getElementById("chargeModal").classList.add("hidden");
  document.getElementById("chargeConfirmModal").classList.add("hidden");
  document.getElementById("chargeAmountInput").value = "";
  syncQuickChargeButtons(0);
}

function openChargeConfirmModal(amount) {
  state.pendingChargeAmount = amount;
  document.getElementById("chargeConfirmAmount").textContent = formatWon(amount);
  document.getElementById("chargeConfirmAfterBalance").textContent = formatWon(state.balance + amount);
  document.getElementById("chargeAmountInput").blur();
  document.getElementById("chargeModal").classList.add("hidden");
  document.getElementById("chargeConfirmModal").classList.remove("hidden");
}

function backToChargeModal() {
  document.getElementById("chargeConfirmModal").classList.add("hidden");
  document.getElementById("chargeModal").classList.remove("hidden");
  setTimeout(() => document.getElementById("chargeAmountInput").focus(), 0);
}

document.getElementById("alertModalConfirmBtn").addEventListener("click", closeAlertModal);
document.getElementById("lookupModalConfirmBtn").addEventListener("click", closeLookupModal);
document.addEventListener("keydown", (e) => {
  if (e.key !== "Escape") return;

  // 가장 위쪽에 열려 있는 팝업부터 하나씩만 닫기
  if (!document.getElementById("alertModal").classList.contains("hidden")) {
    closeAlertModal();
    return;
  }
  if (!document.getElementById("chargeConfirmModal").classList.contains("hidden")) {
    backToChargeModal();
    return;
  }
  if (!document.getElementById("chargeModal").classList.contains("hidden")) {
    closeChargeModal();
    return;
  }
  closeLookupModal();
});

function formatWon(amount) {
  return "₩" + Number(amount || 0).toLocaleString("ko-KR");
}

function generateIdempotencyKey() {
  if (window.crypto && typeof window.crypto.randomUUID === "function") {
    return window.crypto.randomUUID();
  }
  return "ord-" + Date.now() + "-" + Math.random().toString(36).slice(2, 10);
}

async function apiRequest(url, options = {}) {
  const headers = Object.assign({ "Content-Type": "application/json" }, options.headers || {});
  const res = await fetch(url, Object.assign({ credentials: "same-origin" }, options, { headers }));
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || "요청 처리 중 오류가 발생했습니다. (" + res.status + ")");
  }
  return data;
}

// 공용 다운로드 함수 추가
async function downloadInstaller(key, productName) {
  if (!key) {
    showToast("다운로드할 CD-Key 정보가 없습니다.", "error");
    return;
  }

  try {
    const res = await fetch("/api/keys/download?key=" + encodeURIComponent(key), {
      method: "GET",
      credentials: "same-origin"
    });

    if (!res.ok) {
      const data = await res.json().catch(() => ({}));
      throw new Error(data.error || "설치 파일 다운로드 중 오류가 발생했습니다. (" + res.status + ")");
    }

    const disposition = res.headers.get("Content-Disposition") || "";
    const match = disposition.match(/filename="([^"]+)"/);
    const filename = match ? match[1] : (productName || "PersonalOffice") + "-Setup.txt";

    const blob = await res.blob();
    const blobUrl = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = blobUrl;
    link.download = filename;
    document.body.appendChild(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(blobUrl), 1000);
  } catch (err) {
    showToast(err.message, "error");
  }
}


/* 탭 및 화면 전환 */
function switchView(viewName) {
  if (viewName === "login") {
    document.getElementById("loginForm").reset();
    document.getElementById("loginUsername").value = "";
    document.getElementById("loginPassword").value = "";
  }

  if (viewName === "mypage" && !state.user) {
    showToast("로그인이 필요한 화면입니다.", "error");
    viewName = "login";
  }

  if (state.activeTab !== viewName) {
    if (state.activeTab === "lookup") {
      document.getElementById("lookupKeyInput").value = "";
    }
    if (state.activeTab === "activate") {
      document.getElementById("activateKeyInput").value = "";
      updateDownloadBox(null);
    }
    if (state.activeTab === "refund") {
      document.getElementById("refundKeyInput").value = "";
    }
  }
  state.activeTab = viewName;

  document.querySelectorAll(".view-section").forEach((sec) => {
    sec.classList.toggle("hidden", sec.id !== "view-" + viewName);
  });

  document.querySelectorAll(".nav-tab").forEach((btn) => {
    btn.classList.toggle("active", btn.dataset.tab === viewName);
  });

  // 스토어 탭 진입 시 최신 상품 재고와(로그인 상태라면) 내 보유 키 목록도 함께 동기화
  if (viewName === "store") {
    loadProducts();
    if (state.user) {
      loadOrders();
    }
  }

  if (viewName === "activate") {
    renderActivateView();
  }

  if (viewName === "refund") {
    renderRefundView();
  }
  // 1) switchView 내부 (마이페이지 진입 시 최신 목록 다시 조회)
  if (viewName === "mypage") {
    renderMyPage();
    loadWallet();
    loadOrders();
  }

  window.scrollTo({ top: 0, behavior: "smooth" });
}

/* 로그인 상태 UI 반영 */
function renderAuthUI() {
  const isLoggedIn = Boolean(state.user);

  document.getElementById("guestActions").classList.toggle("hidden", isLoggedIn);
  document.getElementById("userActions").classList.toggle("hidden", !isLoggedIn);
  document.getElementById("mypageTabBtn").classList.toggle("hidden", !isLoggedIn);

  if (isLoggedIn) {
    document.getElementById("headerUserName").textContent = (state.user.name || state.user.username) + "님";
  }

  // 로그인 상태 변경 시 인증·환불·마이페이지와 함께 스토어 카드도 다시 그림
  renderActivateView();
  renderRefundView();
  renderMyPage();
  renderProducts();
}

function renderActivateView() {
  const isLoggedIn = Boolean(state.user);
  document.getElementById("activateLoginNotice").classList.toggle("hidden", isLoggedIn);
  document.getElementById("activateForm").classList.toggle("hidden", !isLoggedIn);
  document.getElementById("downloadBox").classList.toggle("hidden", !isLoggedIn);
}

function renderRefundView() {
  const isLoggedIn = Boolean(state.user);
  document.getElementById("refundLoginNotice").classList.toggle("hidden", isLoggedIn);
  document.getElementById("refundForm").classList.toggle("hidden", !isLoggedIn);
}

/* 스토어 렌더링 */
// 내 보유 목록(state.myKeys) 중 활성 상태(UNUSED · ACTIVATED)인 상품 코드만 Set으로 추출
function getOwnedProductCodes() {
  const owned = new Set();
  for (const item of state.myKeys) {
    if (item.status === "UNUSED" || item.status === "ACTIVATED") {
      owned.add(item.product_code);
    }
  }
  return owned;
}

// 스토어 상품 카드 렌더링 (우선순위: 보유 중 -> 품절 -> 구매 가능)
function renderProducts() {
  const grid = document.getElementById("productGrid");
  const tierSelect = document.getElementById("mobileTierSelect");

  if (state.productsError) {
    if (tierSelect) {
      tierSelect.innerHTML = "";
      tierSelect.disabled = true;
    }
    grid.innerHTML = `<div class="empty-state" style="grid-column: 1 / -1;">${state.productsError}</div>`;
    return;
  }

  const list = state.products.filter((p) => p.product_family === state.selectedFamily);
  if (!list.length) {
    if (tierSelect) {
      tierSelect.innerHTML = "";
      tierSelect.disabled = true;
    }
    grid.innerHTML = `<div class="empty-state" style="grid-column: 1 / -1;">표시할 상품이 없습니다.</div>`;
    return;
  }

  const ownedCodes = getOwnedProductCodes();

  if (!list.some((p) => p.tier === state.selectedTier)) {
    state.selectedTier = list[0].tier;
  }

  if (tierSelect) {
    tierSelect.innerHTML = "";
    for (const p of list) {
      const isOwned = ownedCodes.has(p.product_code);
      const isSoldOut = p.stock <= 0;
      const statusText = isOwned ? "보유 중" : isSoldOut ? "품절" : "잔여 " + p.stock + "개";
      const label = (MOBILE_TIER_LABELS[p.tier] || p.tier) + " · " + formatWon(p.price) + " (" + statusText + ")";
      tierSelect.add(new Option(label, p.tier));
    }
    tierSelect.value = state.selectedTier;
    tierSelect.disabled = false;
  }

  grid.innerHTML = list.map((p) => {
    const tierLabel = p.tier === "STD" ? "STANDARD" : p.tier === "PRO" ? "PRO" : "ENTERPRISE";
    const isOwned = ownedCodes.has(p.product_code);
    const isSoldOut = p.stock <= 0;

    // 보유 중이면 재고가 0개여도 품절 대신 보유 중을 우선 표시
    const stockClass = isOwned ? "owned" : isSoldOut ? "soldout" : p.stock <= 5 ? "low" : "";
    const stockText = isOwned ? "보유 중" : isSoldOut ? "품절" : "잔여 " + p.stock + "개";
    const btnClass = isOwned ? "btn btn-outline btn-full buy-btn" : "btn btn-primary btn-full buy-btn";
    const btnText = isOwned ? "이미 보유 중인 상품" : isSoldOut ? "품절" : "구매하기";
    const isDisabled = isOwned || isSoldOut;
    const selectedClass = p.tier === state.selectedTier ? " mobile-selected" : "";

    const features = PRODUCT_FEATURES[p.product_code] || [];
    const featureHtml = features.map((f) => "<li>" + f + "</li>").join("");

    return `
      <article class="product-card${selectedClass}">
        <div>
          <div class="product-top">
            <span class="tier-badge ${p.tier}">${tierLabel}</span>
            <span class="stock-text ${stockClass}">${stockText}</span>
          </div>
          <h3 class="product-name">${p.product_name}</h3>
          <div class="product-price">${formatWon(p.price)}</div>
          <ul class="feature-list">${featureHtml}</ul>
        </div>
        <button class="${btnClass}" data-code="${p.product_code}" type="button" ${isDisabled ? "disabled" : ""}>
          ${btnText}
        </button>
      </article>
    `;
  }).join("");
}

/* 마이페이지 렌더링 */
function renderMyPage() {
  if (!state.user) return;
  document.getElementById("myInfoName").textContent = state.user.name || "-";
  document.getElementById("myInfoUsername").textContent = state.user.username || "-";
  document.getElementById("myInfoPhone").textContent = state.user.phone || "-";
  document.getElementById("myBalance").textContent = formatWon(state.balance);

  const listEl = document.getElementById("myKeyList");
  if (state.ordersError) {
    listEl.innerHTML = `<div class="empty-state">${state.ordersError}</div>`;
    return;
  }
  if (!state.myKeys.length) {
    listEl.innerHTML = `<div class="empty-state">아직 구매한 라이선스가 없습니다. 스토어에서 오피스 제품을 구매하면 여기에 CD-Key가 표시됩니다.</div>`;
    return;
  }

  // 1~11: 키 상태에 따라 우측 액션 버튼 HTML 생성
  listEl.innerHTML = state.myKeys.map((item) => {
    const status = item.status || "UNUSED";
    let actionBtnHtml = "";

    if (status === "ACTIVATED") {
      actionBtnHtml = `<button class="btn btn-green mypage-download-btn" data-key="${item.key}" data-name="${item.product_name}" type="button">다운로드</button>`;
    } else if (status === "REVOKED") {
      actionBtnHtml = `<button class="btn btn-outline" type="button" disabled>환불 완료</button>`;
    } else {
      actionBtnHtml = `<button class="btn btn-primary goto-activate-btn" data-family="${item.product_family}" data-key="${item.key}" type="button">정품 인증</button>`;
    }

    // 13~26: 보관함 항목 카드 렌더링
    return `
    <div class="key-item">
      <div>
        <div style="font-weight: 700;">${item.product_name} <span class="status-badge ${status}">${status}</span></div>
        <div class="key-code">${item.key}</div>
        <div style="font-size: 12px; color: var(--text-muted); margin-top: 2px;">주문번호: ${item.order_id}${item.created_at ? " · 구매일시: " + item.created_at : ""}</div>
      </div>
      <div style="display: flex; gap: 8px;">
        <button class="btn btn-outline copy-key-btn" data-key="${item.key}" type="button">키 복사</button>
        ${actionBtnHtml}
      </div>
    </div>
  `;
  }).join("");
}

/* 다운로드 박스 상태 갱신 */
function updateDownloadBox(productInfo) {
  state.activatedProduct = productInfo;
  const box = document.getElementById("downloadBox");
  const title = document.getElementById("downloadTitle");
  const desc = document.getElementById("downloadDesc");
  const btn = document.getElementById("downloadBtn");

  if (!productInfo) {
    box.classList.remove("ready");
    title.textContent = "설치 파일 다운로드 대기 중";
    desc.textContent = "CD-Key 정품 인증을 완료하면 해당 프로그램 다운로드 버튼이 활성화됩니다.";
    btn.disabled = true;
    btn.textContent = "다운로드";
    return;
  }

  // 1~5: 정품 인증 성공 시 다운로드 박스 활성화 및 안내 문구 갱신
  box.classList.add("ready");
  title.textContent = productInfo.product_name + " 인증 완료";
  desc.textContent = "정품 라이선스가 확인되었습니다. 아래 버튼이나 마이페이지 보관함에서 언제든 설치 파일을 내려받을 수 있습니다.";
  btn.disabled = false;
  btn.textContent = productInfo.product_name + " 다운로드";
}

/* 서버 API 호출 함수들 */
// 2) checkAuth 내부 (새로고침 시 로그인 유지와 함께 지갑·보관함 복구)
async function checkAuth() {
  try {
    const data = await apiRequest("/api/auth/me", { method: "GET" });
    state.user = data.user || data;
    renderAuthUI();
    await loadWallet();
    await loadOrders();
  } catch (_) {
    state.user = null;
    state.balance = 0;
    state.myKeys = [];
    state.ordersError = "";
    renderAuthUI();
  }
}

async function loadWallet() {
  try {
    const data = await apiRequest("/api/wallet", { method: "GET" });
    state.balance = data.balance || 0;
    document.getElementById("myBalance").textContent = formatWon(state.balance);
  } catch (_) { }
}

// 주문 목록 조회 완료 시 마이페이지와 스토어 화면을 함께 갱신
async function loadOrders() {
  try {
    const data = await apiRequest("/api/orders", { method: "GET" });
    state.myKeys = Array.isArray(data.orders) ? data.orders : [];
    state.ordersError = "";
  } catch (err) {
    state.myKeys = [];
    state.ordersError = err.message || "라이선스 목록을 불러오지 못했습니다.";
  }
  renderMyPage();
  renderProducts();
}

async function loadProducts() {
  try {
    const data = await apiRequest("/api/products", { method: "GET" });
    state.products = Array.isArray(data.products) ? data.products : [];
    state.productsError = "";
  } catch (err) {
    state.products = [];
    state.productsError = err.message || "상품 목록을 불러오지 못했습니다.";
  }
  renderProducts();
}

/* 이벤트 연결 */
document.getElementById("brandHomeBtn").addEventListener("click", () => switchView("home"));
document.getElementById("goLoginBtn").addEventListener("click", () => switchView("login"));
document.getElementById("goSignupBtn").addEventListener("click", () => switchView("signup"));

document.getElementById("mainNav").addEventListener("click", (e) => {
  const btn = e.target.closest(".nav-tab");
  if (!btn) return;
  switchView(btn.dataset.tab);
});

document.body.addEventListener("click", (e) => {
  const gotoBtn = e.target.closest("[data-goto]");
  if (gotoBtn) {
    switchView(gotoBtn.dataset.goto);
  }
});

document.getElementById("familySelector").addEventListener("click", (e) => {
  const btn = e.target.closest(".family-btn");
  if (!btn) return;
  state.selectedFamily = btn.dataset.family;
  state.selectedTier = "STD";
  document.querySelectorAll(".family-btn").forEach((b) => {
    b.classList.toggle("active", b === btn);
  });
  renderProducts();
});

const guideGrid = document.querySelector("#view-home .guide-grid");
if (guideGrid) {
  guideGrid.addEventListener("click", (e) => {
    if (!window.matchMedia("(max-width: 640px)").matches) return;
    const card = e.target.closest(".guide-card");
    if (!card) return;
    card.classList.toggle("open");
  });
}

document.getElementById("mobileTierSelect").addEventListener("change", (e) => {
  state.selectedTier = e.target.value;
  renderProducts();
});

/* 상품 구매 */
// 상품 구매 클릭 시 비활성화 버튼 방어 및 오류 발생 시 최신 상태 재동기화
document.getElementById("productGrid").addEventListener("click", async (e) => {
  const btn = e.target.closest(".buy-btn");
  if (!btn || btn.disabled) return;

  if (!state.user) {
    showToast("상품을 구매하려면 먼저 로그인해 주세요.", "error");
    switchView("login");
    return;
  }

  const productCode = btn.dataset.code;
  btn.disabled = true;
  try {
    const data = await apiRequest("/api/orders", {
      method: "POST",
      headers: { "Idempotency-Key": generateIdempotencyKey() },
      body: JSON.stringify({ product_code: productCode })
    });
    state.balance = data.remaining_balance;
    document.getElementById("myBalance").textContent = formatWon(state.balance);
    showToast(data.product_name + " 구매 완료! 마이페이지에서 CD-Key를 확인하세요.", "success");
    await loadProducts();
    await loadOrders();
  } catch (err) {
    showToast(err.message, "error");
    await loadProducts();
    if (state.user) {
      await loadOrders();
    }
  } finally {
    btn.disabled = false;
  }
});

/* 포인트 충전 (마이페이지) */
document.getElementById("view-mypage").addEventListener("click", async (e) => {
  const openChargeBtn = e.target.closest("#openChargeModalBtn");
  if (openChargeBtn) {
    openChargeModal();
    return;
  }

  const copyBtn = e.target.closest(".copy-key-btn");
  if (copyBtn) {
    navigator.clipboard?.writeText(copyBtn.dataset.key);
    showToast("CD-Key를 복사했습니다.", "success");
    return;
  }

  // 1~6: 기존 정품 인증 이동 버튼 처리 (유지)
  const activateBtn = e.target.closest(".goto-activate-btn");
  if (activateBtn) {
    document.getElementById("activateFamily").value = activateBtn.dataset.family;
    document.getElementById("activateKeyInput").value = activateBtn.dataset.key;
    switchView("activate");
    return;
  }

  // 8~13: 마이페이지 다운로드 버튼 클릭 시 동작 확인 팝업 표시 (추가)
  // -> 실제 다운로드 할 수 있도록 수정
  const downloadBtn = e.target.closest(".mypage-download-btn");
  if (downloadBtn) {
    downloadBtn.disabled = true;
    try {
      await downloadInstaller(downloadBtn.dataset.key, downloadBtn.dataset.name);
    } finally {
      downloadBtn.disabled = false;
    }
    return;
  }
});

/* 포인트 충전 팝업 (1단계 입력 · 2단계 최종 확인) */
document.getElementById("chargeModal").addEventListener("click", (e) => {
  const quickBtn = e.target.closest(".charge-quick-btn");
  if (!quickBtn) return;

  const amount = Number(quickBtn.dataset.quickCharge);
  const input = document.getElementById("chargeAmountInput");
  input.value = amount.toLocaleString("ko-KR");
  syncQuickChargeButtons(amount);
  input.focus();
});

document.getElementById("chargeAmountInput").addEventListener("input", (e) => {
  const formatted = formatChargeInputValue(e.target.value);
  e.target.value = formatted;
  syncQuickChargeButtons(parseChargeInputValue(formatted));
});

document.getElementById("chargeCancelBtn").addEventListener("click", closeChargeModal);

document.getElementById("chargeForm").addEventListener("submit", (e) => {
  e.preventDefault();

  const raw = document.getElementById("chargeAmountInput").value.trim();
  if (!raw) {
    showToast("충전할 금액을 입력해 주세요.", "error");
    return;
  }

  const amount = parseChargeInputValue(raw);
  if (amount < CHARGE_MIN_AMOUNT || amount > CHARGE_MAX_AMOUNT) {
    showToast("충전 금액은 1,000원 이상 1,000,000원 이하여야 합니다.", "error");
    return;
  }
  if (amount % CHARGE_UNIT_AMOUNT !== 0) {
    showToast("충전 금액은 1,000원 단위로 입력해 주세요.", "error");
    return;
  }
  if (state.balance + amount > WALLET_MAX_BALANCE) {
    showToast("보유 가능한 최대 포인트(100,000,000원)를 초과합니다.", "error");
    return;
  }

  openChargeConfirmModal(amount);
});

document.getElementById("chargeConfirmBackBtn").addEventListener("click", backToChargeModal);

document.getElementById("chargeConfirmSubmitBtn").addEventListener("click", async () => {
  const amount = state.pendingChargeAmount;
  if (!amount) return;

  const submitBtn = document.getElementById("chargeConfirmSubmitBtn");
  const backBtn = document.getElementById("chargeConfirmBackBtn");
  submitBtn.disabled = true;
  backBtn.disabled = true;

  try {
    const data = await apiRequest("/api/wallet/charge", {
      method: "POST",
      body: JSON.stringify({ amount })
    });
    state.balance = data.balance;
    document.getElementById("myBalance").textContent = formatWon(state.balance);
    closeChargeModal();
    showToast(formatWon(amount) + " 충전이 완료되었습니다.", "success");
  } catch (err) {
    showToast(err.message, "error");
  } finally {
    submitBtn.disabled = false;
    backBtn.disabled = false;
  }
});

/* 라이선스 조회 */
document.getElementById("lookupForm").addEventListener("submit", async (e) => {
  e.preventDefault();
  const key = document.getElementById("lookupKeyInput").value.trim();
  if (!key) {
    showToast("조회할 CD-Key를 입력해 주세요.", "error");
    return;
  }

  try {
    const data = await apiRequest("/api/keys/status?key=" + encodeURIComponent(key), { method: "GET" });
    openLookupModal(data);
  } catch (err) {
    showToast(err.message, "error");
  }
});

/* 정품 인증 -> 다운로드 버튼 활성화 */
/* activateForm submit 핸들러 수정 (빈 값 중앙 팝업 안내 + 성공 시 입력창 초기화) */
document.getElementById("activateForm").addEventListener("submit", async (e) => {
  e.preventDefault();
  const productFamily = document.getElementById("activateFamily").value;
  const key = document.getElementById("activateKeyInput").value.trim();
  if (!key) {
    showToast("인증할 CD-Key를 입력해 주세요.", "error");
    return;
  }

  try {
    const data = await apiRequest("/api/keys/activate", {
      method: "POST",
      body: JSON.stringify({ product_family: productFamily, key })
    });
    document.getElementById("activateKeyInput").value = "";
    updateDownloadBox({
      key,
      product_family: data.product_family || productFamily,
      product_name: data.product_name || productFamily + " 오피스"
    });
    showToast("정품 인증이 완료되었습니다. 아래 버튼이나 마이페이지 보관함에서 설치 파일을 다운로드할 수 있습니다.", "success");
    await loadOrders();
  } catch (err) {
    updateDownloadBox(null);
    showToast(err.message, "error");
  }
});

document.getElementById("downloadBtn").addEventListener("click", async () => {
  if (!state.activatedProduct) return;
  const btn = document.getElementById("downloadBtn");
  btn.disabled = true;
  try {
    await downloadInstaller(state.activatedProduct.key, state.activatedProduct.product_name);
  } finally {
    if (state.activatedProduct) {
      btn.disabled = false;
    }
  }
});

// 환불 신청 폼 제출 처리 (빈 값 중앙 팝업 안내 + 환불 금액 표시)
document.getElementById("refundForm").addEventListener("submit", async (e) => {
  e.preventDefault();
  const key = document.getElementById("refundKeyInput").value.trim();
  if (!key) {
    showToast("환불할 CD-Key를 입력해 주세요.", "error");
    return;
  }

  try {
    const data = await apiRequest("/api/orders/refund", {
      method: "POST",
      body: JSON.stringify({ key })
    });
    state.balance = data.remaining_balance;
    document.getElementById("myBalance").textContent = formatWon(state.balance);
    document.getElementById("refundKeyInput").value = "";
    showToast(formatWon(data.refunded_amount) + " 환불이 완료되어 포인트가 복구되었습니다.", "success");
    await loadProducts();
    await loadOrders();
  } catch (err) {
    showToast(err.message, "error");
  }
});

/* 로그인 */
document.getElementById("loginForm").addEventListener("submit", async (e) => {
  e.preventDefault();
  const username = document.getElementById("loginUsername").value.trim();
  const password = document.getElementById("loginPassword").value;

  try {
    const data = await apiRequest("/api/auth/login", {
      method: "POST",
      body: JSON.stringify({ username, password })
    });
    state.user = data.user || { username, name: data.name || username };
    document.getElementById("loginForm").reset();
    renderAuthUI();

    // 3) loginForm 제출 성공 시
    await loadWallet();
    await loadOrders();

    showToast("로그인되었습니다.", "success");
    switchView("home");
  } catch (err) {
    document.getElementById("loginPassword").value = "";
    showToast(err.message, "error");
  }
});

/* 로그아웃 */
document.getElementById("logoutBtn").addEventListener("click", async () => {
  try {
    await apiRequest("/api/auth/logout", { method: "POST" });
    state.user = null;
    state.balance = 0;
    state.myKeys = [];
    state.ordersError = "";

    document.getElementById("lookupKeyInput").value = "";
    document.getElementById("activateKeyInput").value = "";
    document.getElementById("refundKeyInput").value = "";
    updateDownloadBox(null);

    renderAuthUI();
    showToast("로그아웃되었습니다.", "success");
    switchView("home");
  } catch (err) {
    showToast(err.message, "error");
  }
});

/* 회원가입 보조 기능: 생년월일 드롭다운, 연락처 3칸, 아이디 중복확인 */
let verifiedUsername = "";

function initBirthDateSelectors() {
  const yearEl = document.getElementById("signupBirthYear");
  const monthEl = document.getElementById("signupBirthMonth");
  const dayEl = document.getElementById("signupBirthDay");
  const currentYear = new Date().getFullYear();

  for (let y = currentYear; y >= 1920; y--) {
    yearEl.add(new Option(y + "년", String(y)));
  }
  for (let m = 1; m <= 12; m++) {
    monthEl.add(new Option(m + "월", String(m).padStart(2, "0")));
  }

  function updateDays() {
    const y = Number(yearEl.value) || 2000;
    const m = Number(monthEl.value) || 1;
    const maxDay = new Date(y, m, 0).getDate();
    const prevDay = dayEl.value;

    dayEl.innerHTML = '<option value="">일</option>';
    for (let d = 1; d <= maxDay; d++) {
      const val = String(d).padStart(2, "0");
      dayEl.add(new Option(d + "일", val));
    }
    if (prevDay && Number(prevDay) <= maxDay) {
      dayEl.value = prevDay;
    }
  }

  yearEl.addEventListener("change", updateDays);
  monthEl.addEventListener("change", updateDays);
  updateDays();
}

function initPhoneInputs() {
  const inputs = [
    document.getElementById("signupPhone1"),
    document.getElementById("signupPhone2"),
    document.getElementById("signupPhone3")
  ];

  inputs.forEach((input, idx) => {
    input.addEventListener("input", () => {
      input.value = input.value.replace(/\D/g, "");
      if (input.value.length >= input.maxLength && inputs[idx + 1]) {
        inputs[idx + 1].focus();
      }
    });
  });
}

document.getElementById("signupUsername").addEventListener("input", () => {
  verifiedUsername = "";
  const msgEl = document.getElementById("usernameCheckMsg");
  msgEl.textContent = "";
  msgEl.className = "check-msg";
});

document.getElementById("checkUsernameBtn").addEventListener("click", async () => {
  const username = document.getElementById("signupUsername").value.trim();
  const msgEl = document.getElementById("usernameCheckMsg");

  if (!username) {
    const msg = "아이디를 먼저 입력해 주세요.";
    msgEl.textContent = msg;
    msgEl.className = "check-msg fail";
    showToast(msg, "error");
    return;
  }

  try {
    const data = await apiRequest(
      "/api/auth/check-username?username=" + encodeURIComponent(username),
      { method: "GET" }
    );
    if (data.available) {
      const msg = "사용 가능한 아이디입니다.";
      verifiedUsername = username;
      msgEl.textContent = msg;
      msgEl.className = "check-msg ok";
      showToast(msg, "success");
    } else {
      const msg = data.message || "이미 사용 중인 아이디입니다.";
      verifiedUsername = "";
      msgEl.textContent = msg;
      msgEl.className = "check-msg fail";
      showToast(msg, "error");
    }
  } catch (err) {
    verifiedUsername = "";
    msgEl.textContent = err.message;
    msgEl.className = "check-msg fail";
    showToast(err.message, "error");
  }
});

/* 회원가입 제출 */
document.getElementById("signupForm").addEventListener("submit", async (e) => {
  e.preventDefault();
  const username = document.getElementById("signupUsername").value.trim();
  const password = document.getElementById("signupPassword").value;
  const passwordConfirm = document.getElementById("signupPasswordConfirm").value;
  const name = document.getElementById("signupName").value.trim();

  const year = document.getElementById("signupBirthYear").value;
  const month = document.getElementById("signupBirthMonth").value;
  const day = document.getElementById("signupBirthDay").value;

  const phone1 = document.getElementById("signupPhone1").value.trim();
  const phone2 = document.getElementById("signupPhone2").value.trim();
  const phone3 = document.getElementById("signupPhone3").value.trim();

  if (verifiedUsername !== username) {
    showToast("아이디 중복확인을 먼저 진행해 주세요.", "error");
    return;
  }
  if (password !== passwordConfirm) {
    showToast("비밀번호와 비밀번호 확인이 일치하지 않습니다.", "error");
    return;
  }
  if (!year || !month || !day) {
    showToast("생년월일을 모두 선택해 주세요.", "error");
    return;
  }
  if (phone1.length < 3 || phone2.length < 3 || phone3.length < 4) {
    showToast("연락처를 올바르게 입력해 주세요.", "error");
    return;
  }

  const birthDate = `${year}-${month}-${day}`;
  const phone = `${phone1}-${phone2}-${phone3}`;

  try {
    await apiRequest("/api/auth/signup", {
      method: "POST",
      body: JSON.stringify({
        username,
        password,
        name,
        birth_date: birthDate,
        phone
      })
    });
    document.getElementById("signupForm").reset();
    document.getElementById("signupPhone1").value = "010";
    verifiedUsername = "";
    document.getElementById("usernameCheckMsg").textContent = "";
    showToast("회원가입이 완료되었습니다. 로그인해 주세요.", "success");
    switchView("login");
  } catch (err) {
    showToast(err.message, "error");
  }
});

/* 초기 실행 */
initBirthDateSelectors();
initPhoneInputs();
loadProducts();
checkAuth();