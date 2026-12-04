// AyudaComún · cliente web. Una sola página con rutas por "#/...".
const API = window.CONFIG.API;
const vista = document.getElementById("contenido");
const ESTADOS = { pendiente: "En revisión", aprobado: "Aprobado", destacado: "Destacado" };
const CATEGORIAS = { 1: "Dudas técnicas", 2: "Pagos y facturas", 3: "Uso de la app" };

// Los textos que ve la persona en cada pantalla (la hoja del hito los copia tal cual).
const TEXTOS = {
  cargando: "Cargando comentarios…",
  vacioComunidad: "Todavía no hay comentarios publicados. Vuelve en un rato.",
  vacioMis: "Aún no has escrito comentarios. Escribe el primero.",
  vacioModeracion: "No hay comentarios por revisar. Todo está al día.",
  error: "No pudimos cargar los comentarios. Revisa tu conexión e inténtalo de nuevo.",
};

function esc(t) {
  return String(t ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}

// ---- sesión: el token sale de /login o /registro; aquí solo se lee quién es
function sesion() {
  const t = localStorage.getItem("token");
  if (!t) return null;
  try {
    const p = JSON.parse(atob(t.split(".")[1].replace(/-/g, "+").replace(/_/g, "/")));
    if (p.exp * 1000 < Date.now()) { salir(); return null; }
    return { token: t, rol: p.rol, login: p.login, usuarioId: p.usuario_id };
  } catch { return null; }
}
function salir() {
  localStorage.removeItem("token");
  if (ws) { const w = ws; ws = null; w.close(); }
}

// ---- llamadas a la API, con mensajes en lenguaje de la persona
async function api(ruta, opciones = {}) {
  const s = sesion();
  const cab = { "Content-Type": "application/json" };
  if (s) cab.Authorization = "Bearer " + s.token;
  let r;
  try { r = await fetch(API + ruta, { ...opciones, headers: cab }); }
  catch { throw new Error("No pudimos conectar con el servidor. Revisa tu conexión e inténtalo de nuevo."); }
  const texto = await r.text();
  if (!r.ok) {
    if (r.status === 401 && s) { salir(); location.hash = "#/entrar"; throw new Error("Tu sesión terminó. Entra de nuevo."); }
    if (r.status === 403) throw new Error("No tienes permiso para hacer esto.");
    if (r.status === 429) throw new Error("Hiciste muchos intentos seguidos. Espera un minuto e inténtalo otra vez.");
    if (r.status >= 500) throw new Error("Algo salió mal de nuestro lado. Inténtalo en unos minutos.");
    throw new Error(texto.trim() || "No se pudo completar la acción.");
  }
  try { return texto ? JSON.parse(texto) : null; } catch { return null; }
}

function mostrarError(zona, e) { zona.innerHTML = `<p class="mensaje error">${esc(e.message)}</p>`; }

// ---- avisos en vivo (WebSocket con el token en la dirección)
let ws = null;
function conectarAvisos() {
  const s = sesion();
  if (!s || ws) return;
  const sock = new WebSocket(API.replace(/^http/, "ws") + "/ws?token=" + encodeURIComponent(s.token));
  ws = sock;
  sock.onmessage = (e) => {
    let a; try { a = JSON.parse(e.data); } catch { return; }
    avisar(a);
    if (["#/mis", "#/moderacion", "#/comunidad"].includes(location.hash)) rutas();
  };
  sock.onclose = () => { if (ws === sock) { ws = null; if (sesion()) setTimeout(conectarAvisos, 5000); } };
}
function avisar(a) {
  mostrarAviso(a.estado
    ? `Tu comentario ${a.id} pasó a «${ESTADOS[a.estado] || a.estado}»`
    : `Hay un comentario nuevo por revisar (${a.id})`);
}
function mostrarAviso(texto) {
  const caja = document.getElementById("avisos");
  const p = document.createElement("p");
  p.className = "aviso"; p.textContent = texto;
  caja.appendChild(p);
  setTimeout(() => p.remove(), 8000);
}

// ---- navegación
function menu() {
  const s = sesion();
  const enlaces = [["#/", "Inicio"], ["#/comunidad", "Comunidad"]];
  if (s) enlaces.push(["#/mis", "Mis comentarios"], ["#/nuevo", "Escribir"]);
  if (s && s.rol === "moderador") enlaces.push(["#/moderacion", "Moderación"]);
  enlaces.push(s ? ["#/salir", `Salir (${s.login})`] : ["#/entrar", "Entrar"]);
  enlaces.push(["privacidad.html", "Privacidad"]);
  document.getElementById("menu").innerHTML = enlaces.map(([h, t]) => `<a href="${h}">${esc(t)}</a>`).join("");
}

function badge(estado) { return `<span class="estado ${esc(estado)}">${esc(ESTADOS[estado] || estado)}</span>`; }
function fecha(f) { return new Date(f).toLocaleString("es-EC", { dateStyle: "medium", timeStyle: "short" }); }

function tarjeta(c, acciones) {
  const cat = CATEGORIAS[c.categoria_id] ? `<small>${esc(CATEGORIAS[c.categoria_id])} · </small>` : "";
  return `<article class="tarjeta">${badge(c.estado)}<p>${esc(c.texto)}</p><small>${cat}${esc(fecha(c.creado))} · comentario ${c.id}</small>${acciones || ""}</article>`;
}

// ---- pantallas
function inicio() {
  const s = sesion();
  const origen = localStorage.getItem("origen");
  vista.innerHTML = `
    <section class="tarjeta"><h1>La comunidad que resuelve tus dudas</h1>
      <p>Pregunta, comenta y recibe ayuda de personas de tu comunidad. Los moderadores revisan cada comentario para que lo que leas sea útil.</p>
      ${s ? `<a class="boton" href="#/nuevo">Escribir un comentario</a>` : `<a class="boton" href="#/registro">Crear mi cuenta</a> <a href="#/entrar">Ya tengo cuenta</a>`}
    </section>
    ${origen ? `<section class="tarjeta cupon"><p>Llegaste por nuestra publicación. Tu cupón de bienvenida:</p>
      <p><strong data-cupon>${esc(window.CONFIG.CUPON)}</strong></p><p>Úsalo al pagar para destacar tu comentario.</p></section>` : ""}`;
}

function formEntrar(titulo, campos, textoBoton, alEnviar) {
  vista.innerHTML = `<section class="tarjeta"><h1>${titulo}</h1><form id="f">${campos}<button type="submit">${textoBoton}</button></form><div id="zona"></div></section>`;
  const f = document.getElementById("f"), zona = document.getElementById("zona");
  f.addEventListener("submit", async (ev) => {
    ev.preventDefault();
    const b = f.querySelector("button"); b.disabled = true; zona.innerHTML = `<p class="mensaje cargando">Un momento…</p>`;
    try { await alEnviar(Object.fromEntries(new FormData(f))); }
    catch (e) { mostrarError(zona, e); b.disabled = false; }
  });
}

function entrar() {
  formEntrar("Entrar",
    `<label>Usuario<input name="usuario" autocomplete="username" required></label>
     <label>Clave<input name="clave" type="password" autocomplete="current-password" required></label>`,
    "Entrar", async (d) => {
      const r = await api("/login", { method: "POST", body: JSON.stringify({ usuario: d.usuario, clave: d.clave }) });
      localStorage.setItem("token", r.token); conectarAvisos(); location.hash = "#/comunidad";
    });
}

function registro() {
  formEntrar("Crear mi cuenta",
    `<label>Nombre<input name="nombre" autocomplete="name" required></label>
     <label>Correo<input name="correo" type="email" autocomplete="email" required></label>
     <label>Usuario (minúsculas, sin espacios)<input name="usuario" autocomplete="username" required></label>
     <label>Clave (mínimo 8 caracteres)<input name="clave" type="password" autocomplete="new-password" minlength="8" required></label>
     <label class="check"><input name="acepta_contacto" type="checkbox"> ¿Podemos escribirte para una pregunta corta sobre tu experiencia?</label>
     <p><small>Al crear tu cuenta aceptas el <a href="privacidad.html">aviso de privacidad</a>.</small></p>`,
    "Crear cuenta", async (d) => {
      const r = await api("/registro", { method: "POST", body: JSON.stringify({
        nombre: d.nombre, correo: d.correo, usuario: d.usuario, clave: d.clave,
        origen: localStorage.getItem("origen") || "", llego: localStorage.getItem("llego") || "",
        acepta_contacto: d.acepta_contacto === "on",
      }) });
      localStorage.setItem("token", r.token); conectarAvisos(); location.hash = "#/comunidad";
    });
}

async function listar(titulo, filtro, vacio) {
  vista.innerHTML = `<section><h1>${titulo}</h1><div id="zona"><p class="mensaje cargando">${TEXTOS.cargando}</p></div></section>`;
  const zona = document.getElementById("zona");
  try {
    const todos = (await api("/comentarios")) || [];
    const lista = todos.filter(filtro);
    zona.innerHTML = lista.length ? lista.map((c) => tarjeta(c, accionesDe(c))).join("") : `<p class="mensaje vacio">${vacio}</p>`;
  } catch (e) { mostrarError(zona, new Error(e.message.startsWith("Tu sesión") ? e.message : TEXTOS.error)); }
}
function accionesDe(c) {
  const s = sesion();
  if (!s || s.rol !== "moderador" || location.hash !== "#/moderacion") return "";
  const sig = c.estado === "pendiente" ? ["aprobado", "Aprobar"] : c.estado === "aprobado" ? ["destacado", "Destacar"] : null;
  return `<p class="acciones">${sig ? `<button data-accion="estado" data-id="${c.id}" data-estado="${sig[0]}">${sig[1]}</button>` : ""}
    <button class="secundario" data-accion="borrar" data-id="${c.id}">Borrar</button></p>`;
}

const comunidad = () => listar("Comunidad", (c) => c.estado !== "pendiente", TEXTOS.vacioComunidad);
function mis() {
  const s = sesion(); if (!s) return pedirEntrada();
  return listar("Mis comentarios", (c) => c.usuario_id === s.usuarioId, TEXTOS.vacioMis);
}
function moderacion() {
  const s = sesion(); if (!s) return pedirEntrada();
  if (s.rol !== "moderador") { vista.innerHTML = `<p class="mensaje error">Esta pantalla es solo para moderadores.</p>`; return; }
  return listar("Moderación", () => true, TEXTOS.vacioModeracion);
}
function nuevo() {
  const s = sesion(); if (!s) return pedirEntrada();
  formEntrar("Escribir un comentario",
    `<label>Tema<select name="categoria_id">${Object.entries(CATEGORIAS).map(([i, n]) => `<option value="${i}">${esc(n)}</option>`).join("")}</select></label>
     <label>Tu comentario<textarea name="texto" rows="5" maxlength="1000" required></textarea></label>`,
    "Publicar", async (d) => {
      await api("/comentarios", { method: "POST", body: JSON.stringify({ texto: d.texto, categoria_id: Number(d.categoria_id) }) });
      location.hash = "#/mis";
      mostrarAviso("Listo: tu comentario quedó en revisión. Te avisaremos cuando un moderador lo revise.");
    });
}
function pedirEntrada() { vista.innerHTML = `<p class="mensaje vacio">Para ver esta pantalla, <a href="#/entrar">entra</a> o <a href="#/registro">crea tu cuenta</a>.</p>`; }

// acciones del moderador (se escucha en toda la página)
document.addEventListener("click", async (ev) => {
  const b = ev.target.closest("button[data-accion]"); if (!b) return;
  b.disabled = true;
  try {
    if (b.dataset.accion === "estado") await api(`/comentarios/${b.dataset.id}/estado`, { method: "PATCH", body: JSON.stringify({ estado: b.dataset.estado }) });
    else await api(`/comentarios/${b.dataset.id}`, { method: "DELETE" });
    rutas();
  } catch (e) { b.disabled = false; b.insertAdjacentHTML("afterend", `<span class="mensaje error">${esc(e.message)}</span>`); }
});

const RUTAS = { "#/": inicio, "#/registro": registro, "#/entrar": entrar, "#/comunidad": comunidad, "#/mis": mis, "#/nuevo": nuevo, "#/moderacion": moderacion };
function rutas() {
  if (location.hash === "#/salir") { salir(); location.hash = "#/"; return; }
  menu();
  (RUTAS[location.hash || "#/"] || inicio)();
}
window.addEventListener("hashchange", rutas);
conectarAvisos();
rutas();
