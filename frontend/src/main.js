const TOKEN_KEY = "shorturl.token";
const NAME_KEY = "shorturl.name";
const ID_KEY = "shorturl.userId";

const sessionEl = document.querySelector("#session");
const listEl = document.querySelector("#list");
const countEl = document.querySelector("#count");
const createForm = document.querySelector("#create-form");
const longInput = document.querySelector("#long-url");
const createNote = document.querySelector("#create-note");
const auth = document.querySelector("#auth");
const authForm = document.querySelector("#auth-form");
const authName = document.querySelector("#auth-name");
const authPassword = document.querySelector("#auth-password");
const authRole = document.querySelector("#auth-role");
const roleField = document.querySelector("#role-field");
const authError = document.querySelector("#auth-error");
const authClose = document.querySelector("#auth-close");
const toast = document.querySelector("#toast");

let mode = "login";
let links = [];

function token() {
  return localStorage.getItem(TOKEN_KEY) || "";
}

function userName() {
  return localStorage.getItem(NAME_KEY) || "";
}

function userId() {
  return localStorage.getItem(ID_KEY) || "";
}

function decodeUserId(jwt) {
  try {
    const part = jwt.split(".")[1].replace(/-/g, "+").replace(/_/g, "/");
    const padded = part + "=".repeat((4 - (part.length % 4)) % 4);
    const payload = JSON.parse(atob(padded));
    return payload.id || "";
  } catch {
    return "";
  }
}

function showToast(text) {
  toast.hidden = false;
  toast.textContent = text;
  clearTimeout(showToast.timer);
  showToast.timer = setTimeout(() => {
    toast.hidden = true;
  }, 2200);
}

function setNote(text, isError = false) {
  createNote.textContent = text;
  createNote.classList.toggle("is-error", isError);
}

async function readBody(res) {
  const text = await res.text();
  if (!text) return {};
  try {
    return JSON.parse(text);
  } catch {
    return { error: text };
  }
}

function errorText(data) {
  return data.error || data.Error || "Запрос не прошёл";
}

function renderSession() {
  const name = userName();
  if (!name) {
    sessionEl.innerHTML = `<button class="solid" type="button" id="open-auth">Войти</button>`;
    sessionEl.querySelector("#open-auth").addEventListener("click", openAuth);
    setNote("Чтобы сжать ссылку, сначала войдите.");
    return;
  }
  sessionEl.innerHTML = `
    <span class="who">${name}</span>
    <button class="ghost" type="button" id="logout">Выйти</button>
  `;
  sessionEl.querySelector("#logout").addEventListener("click", () => {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(NAME_KEY);
    localStorage.removeItem(ID_KEY);
    renderSession();
    renderList();
  });
  setNote("");
}

function openAuth() {
  authError.textContent = "";
  auth.showModal();
}

function setMode(next) {
  mode = next;
  authForm.querySelectorAll(".tab").forEach((tab) => {
    tab.classList.toggle("is-on", tab.dataset.mode === next);
  });
  roleField.hidden = next !== "register";
  authForm.querySelector(".solid").textContent = next === "register" ? "Создать аккаунт" : "Войти";
  authPassword.autocomplete = next === "register" ? "new-password" : "current-password";
}

function renderList() {
  countEl.textContent = links.length ? String(links.length) : "";
  if (!links.length) {
    listEl.innerHTML = `<p class="empty">Пока пусто. Первая ссылка появится здесь.</p>`;
    return;
  }

  const mine = userName();
  listEl.innerHTML = links
    .map((item) => {
      const own = mine && item.author_name === mine ? " is-mine" : "";
      return `
        <article class="row${own}" data-id="${item.id}">
          <div>
            <p class="author">${escapeHtml(item.author_name || "без имени")}</p>
            <p class="long">${escapeHtml(item.imput_url || "")}</p>
            <p class="short">${escapeHtml(item.short_url || "")}</p>
          </div>
          <div class="actions">
            <button class="icon-btn" type="button" data-act="copy">Копировать</button>
            ${own ? `<button class="icon-btn" type="button" data-act="hide">Скрыть</button>
            <button class="icon-btn is-danger" type="button" data-act="delete">Удалить</button>` : ""}
          </div>
        </article>
      `;
    })
    .join("");
}

function escapeHtml(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

async function loadLinks() {
  try {
    const res = await fetch("/url/urls");
    const data = await readBody(res);
    if (!res.ok) throw new Error(errorText(data));
    links = Array.isArray(data) ? data : [];
  } catch (err) {
    links = [];
    setNote(err.message || "Список ссылок недоступен", true);
  }
  renderList();
}

async function createLink(inputUrl) {
  const res = await fetch("/url/api/short_url", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${token()}`,
    },
    body: JSON.stringify({ imput_url: inputUrl }),
  });
  const data = await readBody(res);
  if (!res.ok) throw new Error(errorText(data));
  return data;
}

async function mutate(path, id) {
  const res = await fetch(path, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${token()}`,
    },
    body: JSON.stringify({ id, user_id: userId() }),
  });
  if (res.status === 204) return;
  const data = await readBody(res);
  if (!res.ok) throw new Error(errorText(data));
}

authForm.querySelectorAll(".tab").forEach((tab) => {
  tab.addEventListener("click", () => setMode(tab.dataset.mode));
});

authClose.addEventListener("click", () => auth.close());

authForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  authError.textContent = "";
  const name = authName.value.trim();
  const password = authPassword.value;
  try {
    if (mode === "register") {
      const res = await fetch("/user/register", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ name, password, role: authRole.value }),
      });
      const data = await readBody(res);
      if (!res.ok) throw new Error(errorText(data));
    }

    const res = await fetch("/user/login", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name, password }),
    });
    const data = await readBody(res);
    if (!res.ok) throw new Error(errorText(data));
    if (!data.Token) throw new Error("Сервис не вернул токен");

    localStorage.setItem(TOKEN_KEY, data.Token);
    localStorage.setItem(NAME_KEY, data["Вы вошли в аккаунт: "] || name);
    localStorage.setItem(ID_KEY, decodeUserId(data.Token));
    auth.close();
    authForm.reset();
    setMode("login");
    renderSession();
    showToast(`Вы вошли как ${userName()}`);
  } catch (err) {
    authError.textContent = err.message;
  }
});

createForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (!token()) {
    openAuth();
    return;
  }
  const button = createForm.querySelector("button");
  button.disabled = true;
  setNote("");
  try {
    const created = await createLink(longInput.value.trim());
    longInput.value = "";
    showToast("Ссылка готова");
    setNote(created.short_url || "");
    await loadLinks();
  } catch (err) {
    setNote(err.message, true);
  } finally {
    button.disabled = false;
  }
});

listEl.addEventListener("click", async (event) => {
  const button = event.target.closest("button");
  if (!button) return;
  const row = button.closest(".row");
  const item = links.find((link) => link.id === row.dataset.id);
  if (!item) return;

  try {
    if (button.dataset.act === "copy") {
      await navigator.clipboard.writeText(item.short_url || "");
      showToast("Скопировано");
      return;
    }
    if (button.dataset.act === "hide") {
      await mutate("/url/api/soft_delete", item.id);
      showToast("Ссылка скрыта");
      await loadLinks();
      return;
    }
    if (button.dataset.act === "delete") {
      if (button.dataset.armed !== "1") {
        button.dataset.armed = "1";
        button.textContent = "Точно удалить";
        return;
      }
      await mutate("/url/api/delete_forever", item.id);
      showToast("Ссылка удалена");
      await loadLinks();
    }
  } catch (err) {
    showToast(err.message);
  }
});

renderSession();
loadLinks();
