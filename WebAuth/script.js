const API_URL = "";

if (document.getElementById("logoutBtn")){
  fetch(`${API_URL}/check-session`,{
    method : "GET",
    credentials : "include"
  })

  .then(response => {
    if (!response.ok){
      window.location.href = "Login.html";
    }
  })

  .catch(()=>{
    window.location.href = "Login.html";
  })
}

const registerForm = document.getElementById("registerForm");
if (registerForm) {
  const submitBtn = registerForm.querySelector("#submitBtn");
  const errorEl = registerForm.querySelector("#error");

  registerForm.addEventListener("submit", (e) => {
    e.preventDefault();
    errorEl.textContent = "";
    submitBtn.disabled = true;
    submitBtn.textContent = "Memproses...";

    const username = document.getElementById("username").value;
    const password = document.getElementById("password").value;

    fetch(`${API_URL}/register`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ username, password })
    })
    .then(response => {
      if (!response.ok) {
        return response.text().then(msg => { throw new Error(msg); });
      }
      return response.text();
    })
    .then(() => {
      window.location.href = "Login.html";
    })
    .catch(error => {
      errorEl.textContent = error.message;
      submitBtn.disabled = false;
      submitBtn.textContent = "Daftar";
    });
  });
}

const loginForm = document.getElementById("loginForm");
if (loginForm) {
  const submitBtn = loginForm.querySelector("#submitBtn");
  const errorEl = loginForm.querySelector("#error");

  loginForm.addEventListener("submit", (e) => {
    e.preventDefault();
    errorEl.textContent = "";
    submitBtn.disabled = true;
    submitBtn.textContent = "Memproses...";

    const username = document.getElementById("username").value;
    const password = document.getElementById("password").value;

    fetch(`${API_URL}/login`, {
      method: "POST",
      credentials: "include",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ username, password })
    })
    .then(response => {
      if (!response.ok) {
        return response.text().then(msg => { throw new Error(msg); });
      }
      return response.text();
    })
    .then(() => {
      window.location.href = "Dashboard.html";
    })
    .catch(error => {
      errorEl.textContent = error.message;
      submitBtn.disabled = false;
      submitBtn.textContent = "Masuk";
    });
  });
}

const logoutBtn = document.getElementById("logoutBtn");
if (logoutBtn) {
  logoutBtn.addEventListener("click", () => {
    const errorEl = document.getElementById("error");
    logoutBtn.disabled = true;
    logoutBtn.textContent = "Memproses...";

    fetch(`${API_URL}/logout`, {
      method: "POST",
      credentials: "include"
    })
    .then(response => {
      if (!response.ok) {
        return response.text().then(msg => { throw new Error(msg); });
      }
      return response.text();
    })
    .then(() => {
      window.location.href = "Login.html";
    })
    .catch(error => {
      errorEl.textContent = error.message;
      logoutBtn.disabled = false;
      logoutBtn.textContent = "Keluar";
    });
  });
}