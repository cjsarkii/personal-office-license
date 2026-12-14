const DEFAULT_PRODUCTS = [
      { code: "WORD-STD", family: "WORD", tier: "STD", name: "퍼스널워드 Standard", price: 19000, stock: 30, features: ["문서 작성 · PDF 내보내기", "개인용 정품 라이선스", "기본 서식 템플릿 50종"] },
      { code: "WORD-PRO", family: "WORD", tier: "PRO", name: "퍼스널워드 Pro", price: 49000, stock: 15, features: ["고급 문서 비교 · 변경 추적", "맞춤법 · 문체 자동 교정", "업무용 고급 템플릿 200종"] },
      { code: "WORD-ENT", family: "WORD", tier: "ENT", name: "퍼스널워드 Enterprise", price: 119000, stock: 5, features: ["문서 DRM 암호화 · 워터마크", "전자결재 양식 · 매크로 지원", "기업 전용 감사 이력 관리"] },
      { code: "CELL-STD", family: "CELL", tier: "STD", name: "퍼스널셀 Standard", price: 24000, stock: 30, features: ["기본 수식 · 차트 작성", "CSV · XLSX 호환 지원", "개인용 재무 서식 제공"] },
      { code: "CELL-PRO", family: "CELL", tier: "PRO", name: "퍼스널셀 Pro", price: 59000, stock: 15, features: ["피벗 테이블 · 고급 데이터 분석", "대용량 시트 고속 처리", "자동화 매크로 편집기"] },
      { code: "CELL-ENT", family: "CELL", tier: "ENT", name: "퍼스널셀 Enterprise", price: 139000, stock: 5, features: ["외부 DB 연동 · 실시간 집계", "시트 권한 제어 · 암호화", "기업용 감사 로그 지원"] },
      { code: "POINT-STD", family: "POINT", tier: "STD", name: "퍼스널포인트 Standard", price: 19000, stock: 30, features: ["슬라이드 제작 · PDF 변환", "기본 테마 40종 제공", "발표자 노트 모드"] },
      { code: "POINT-PRO", family: "POINT", tier: "PRO", name: "퍼스널포인트 Pro", price: 49000, stock: 15, features: ["고급 화면 전환 · 애니메이션", "영상 내보내기(Full HD)", "디자이너 추천 레이아웃"] },
      { code: "POINT-ENT", family: "POINT", tier: "ENT", name: "퍼스널포인트 Enterprise", price: 119000, stock: 5, features: ["브랜드 디자인 시스템 고정", "발표 파일 DRM 보호", "기업 전용 협업 템플릿"] }
    ];

    const state = {
      user: null,
      activeTab: "home",
      selectedFamily: "WORD",
      products: DEFAULT_PRODUCTS,
      balance: 0,
      myKeys: [],
      activatedProduct: null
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

    document.getElementById("alertModalConfirmBtn").addEventListener("click", closeAlertModal);
    document.addEventListener("keydown", (e) => {
      if (e.key === "Escape") {
        closeAlertModal();
      }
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

      state.activeTab = viewName;

      document.querySelectorAll(".view-section").forEach((sec) => {
        sec.classList.toggle("hidden", sec.id !== "view-" + viewName);
      });

      document.querySelectorAll(".nav-tab").forEach((btn) => {
        btn.classList.toggle("active", btn.dataset.tab === viewName);
      });

      if (viewName === "refund") {
        renderRefundView();
      }
      if (viewName === "mypage") {
        renderMyPage();
        loadWallet();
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

      renderRefundView();
      renderMyPage();
    }

    function renderRefundView() {
      const isLoggedIn = Boolean(state.user);
      document.getElementById("refundLoginNotice").classList.toggle("hidden", isLoggedIn);
      document.getElementById("refundForm").classList.toggle("hidden", !isLoggedIn);
    }

    /* 스토어 렌더링 */
    function renderProducts() {
      const grid = document.getElementById("productGrid");
      const list = state.products.filter((p) => p.family === state.selectedFamily);

      grid.innerHTML = list.map((p) => {
        const tierLabel = p.tier === "STD" ? "STANDARD" : p.tier === "PRO" ? "PRO" : "ENTERPRISE";
        const stockClass = p.stock <= 0 ? "soldout" : p.stock <= 5 ? "low" : "";
        const stockText = p.stock <= 0 ? "품절" : "잔여 " + p.stock + "개";
        const featureHtml = (p.features || []).map((f) => "<li>" + f + "</li>").join("");

        return `
          <article class="product-card">
            <div>
              <div class="product-top">
                <span class="tier-badge ${p.tier}">${tierLabel}</span>
                <span class="stock-text ${stockClass}">${stockText}</span>
              </div>
              <h3 class="product-name">${p.name}</h3>
              <div class="product-price">${formatWon(p.price)}</div>
              <ul class="feature-list">${featureHtml}</ul>
            </div>
            <button class="btn btn-primary btn-full buy-btn" data-code="${p.code}" type="button" ${p.stock <= 0 ? "disabled" : ""}>
              ${p.stock <= 0 ? "품절" : "구매하기"}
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
      if (!state.myKeys.length) {
        listEl.innerHTML = `<div class="empty-state">아직 구매한 라이선스가 없습니다. 스토어에서 오피스 제품을 구매하면 여기에 CD-Key가 표시됩니다.</div>`;
        return;
      }

      listEl.innerHTML = state.myKeys.map((item) => `
        <div class="key-item">
          <div>
            <div style="font-weight: 700;">${item.product_name} <span class="status-badge ${item.status || "UNUSED"}">${item.status || "UNUSED"}</span></div>
            <div class="key-code">${item.key}</div>
            <div style="font-size: 12px; color: var(--text-muted); margin-top: 2px;">주문번호: ${item.order_id}</div>
          </div>
          <div style="display: flex; gap: 8px;">
            <button class="btn btn-outline copy-key-btn" data-key="${item.key}" type="button">키 복사</button>
            <button class="btn btn-primary goto-activate-btn" data-family="${item.product_family}" data-key="${item.key}" type="button">정품 인증</button>
          </div>
        </div>
      `).join("");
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

      box.classList.add("ready");
      title.textContent = productInfo.product_name + " 인증 완료";
      desc.textContent = "정품 라이선스가 확인되었습니다. 아래 버튼을 눌러 설치 파일을 내려받을 수 있습니다.";
      btn.disabled = false;
      btn.textContent = productInfo.product_name + " 다운로드";
    }

    /* 서버 API 호출 함수들 */
    async function checkAuth() {
      try {
        const data = await apiRequest("/api/auth/me", { method: "GET" });
        state.user = data.user || data;
        renderAuthUI();
        await loadWallet();
      } catch (_) {
        state.user = null;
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

    async function loadProducts() {
      try {
        const data = await apiRequest("/api/products", { method: "GET" });
        if (Array.isArray(data.products) && data.products.length > 0) {
          state.products = data.products;
        }
      } catch (_) {
        // 상품 API 구현 전에는 기본 상품 목록으로 화면 유지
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
      document.querySelectorAll(".family-btn").forEach((b) => {
        b.classList.toggle("active", b === btn);
      });
      renderProducts();
    });

    /* 상품 구매 */
    document.getElementById("productGrid").addEventListener("click", async (e) => {
      const btn = e.target.closest(".buy-btn");
      if (!btn) return;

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
        state.myKeys.unshift({
          order_id: data.order_id,
          key: data.key,
          product_family: data.product_family,
          product_name: data.product_name,
          status: "UNUSED"
        });
        showToast(data.product_name + " 구매 완료! 마이페이지에서 CD-Key를 확인하세요.", "success");
        loadProducts();
      } catch (err) {
        showToast(err.message, "error");
      } finally {
        btn.disabled = false;
      }
    });

    /* 포인트 충전 (마이페이지) */
    document.getElementById("view-mypage").addEventListener("click", async (e) => {
      const chargeBtn = e.target.closest("[data-charge]");
      if (chargeBtn) {
        const amount = Number(chargeBtn.dataset.charge);
        try {
          const data = await apiRequest("/api/wallet/charge", {
            method: "POST",
            body: JSON.stringify({ amount })
          });
          state.balance = data.balance;
          document.getElementById("myBalance").textContent = formatWon(state.balance);
          showToast(formatWon(amount) + " 충전 완료", "success");
        } catch (err) {
          showToast(err.message, "error");
        }
        return;
      }

      const copyBtn = e.target.closest(".copy-key-btn");
      if (copyBtn) {
        navigator.clipboard?.writeText(copyBtn.dataset.key);
        showToast("CD-Key를 복사했습니다.", "success");
        return;
      }

      const activateBtn = e.target.closest(".goto-activate-btn");
      if (activateBtn) {
        document.getElementById("activateFamily").value = activateBtn.dataset.family;
        document.getElementById("activateKeyInput").value = activateBtn.dataset.key;
        switchView("activate");
      }
    });

    /* 라이선스 조회 */
    document.getElementById("lookupForm").addEventListener("submit", async (e) => {
      e.preventDefault();
      const key = document.getElementById("lookupKeyInput").value.trim();
      if (!key) return;

      const box = document.getElementById("lookupResult");
      try {
        const data = await apiRequest("/api/keys/status?key=" + encodeURIComponent(key), { method: "GET" });
        box.classList.remove("hidden");
        box.innerHTML = `
          <div class="result-row"><span class="result-key">CD-Key</span><span class="result-val">${data.key}</span></div>
          <div class="result-row"><span class="result-key">제품명</span><span class="result-val">${data.product_name}</span></div>
          <div class="result-row"><span class="result-key">제품군 / 등급</span><span class="result-val">${data.product_family} / ${data.tier}</span></div>
          <div class="result-row"><span class="result-key">현재 상태</span><span class="status-badge ${data.status}">${data.status}</span></div>
        `;
      } catch (err) {
        box.classList.add("hidden");
        showToast(err.message, "error");
      }
    });

    /* 정품 인증 -> 다운로드 버튼 활성화 */
    document.getElementById("activateForm").addEventListener("submit", async (e) => {
      e.preventDefault();
      const productFamily = document.getElementById("activateFamily").value;
      const key = document.getElementById("activateKeyInput").value.trim();
      if (!key) return;

      try {
        const data = await apiRequest("/api/keys/activate", {
          method: "POST",
          body: JSON.stringify({ product_family: productFamily, key })
        });
        updateDownloadBox({
          product_family: data.product_family || productFamily,
          product_name: data.product_name || productFamily + " 오피스"
        });
        showToast("정품 인증이 완료되었습니다. 다운로드 버튼이 활성화되었습니다.", "success");
      } catch (err) {
        updateDownloadBox(null);
        showToast(err.message, "error");
      }
    });

    document.getElementById("downloadBtn").addEventListener("click", () => {
      if (!state.activatedProduct) return;
      showToast(state.activatedProduct.product_name + " 설치 파일 다운로드를 시작합니다. (화면 동작 확인용)", "success");
    });

    /* 환불 신청 */
    document.getElementById("refundForm").addEventListener("submit", async (e) => {
      e.preventDefault();
      const orderId = document.getElementById("refundOrderId").value.trim();
      if (!orderId) return;

      try {
        const data = await apiRequest("/api/orders/refund", {
          method: "POST",
          body: JSON.stringify({ order_id: orderId })
        });
        state.balance = data.remaining_balance;
        document.getElementById("refundOrderId").value = "";
        showToast("환불이 완료되어 포인트가 복구되었습니다.", "success");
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
        await loadWallet();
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
    renderProducts();
    checkAuth();