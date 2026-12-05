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
  cargandoReportes: "Cargando reportes…",
  vacioReportes: "Todavía no hay comentarios para reportar. Cuando la comunidad participe, verás aquí los números.",
  errorReportes: "No pudimos cargar los reportes. Revisa tu conexión e inténtalo de nuevo.",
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
let sondeo = null; // el temporizador que revisa un pago pendiente
function conectarAvisos() {
  const s = sesion();
  if (!s || ws) return;
  const sock = new WebSocket(API.replace(/^http/, "ws") + "/ws?token=" + encodeURIComponent(s.token));
  ws = sock;
  sock.onmessage = (e) => {
    let a; try { a = JSON.parse(e.data); } catch { return; }
    avisar(a);
    if (["#/mis", "#/moderacion", "#/reportes", "#/comunidad"].includes(location.hash)
      || (a.tipo === "pago" && location.hash.startsWith("#/pago/"))) rutas();
  };
  sock.onclose = () => { if (ws === sock) { ws = null; if (sesion()) setTimeout(conectarAvisos, 5000); } };
}
function avisar(a) {
  if (a.tipo === "pago") {
    mostrarAviso(a.estado === "pago_aprobado"
      ? `Tu pago del comentario ${a.id} fue aprobado. Tu comentario ya está destacado.`
      : `Tu pago del comentario ${a.id} fue rechazado. Puedes intentarlo con otra tarjeta.`);
    return;
  }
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
  if (s && s.rol === "moderador") enlaces.push(["#/moderacion", "Moderación"], ["#/reportes", "Reportes"]);
  enlaces.push(s ? ["#/salir", `Salir (${s.login})`] : ["#/entrar", "Entrar"]);
  enlaces.push(["privacidad.html", "Privacidad"]);
  document.getElementById("menu").innerHTML = enlaces.map(([h, t]) => `<a href="${h}">${esc(t)}</a>`).join("");
}

function badge(estado) { return `<span class="estado ${esc(estado)}">${esc(ESTADOS[estado] || estado)}</span>`; }
function fecha(f) { return new Date(f).toLocaleString("es-EC", { dateStyle: "medium", timeStyle: "short" }); }

function tarjeta(c, acciones, autor) {
  const cat = CATEGORIAS[c.categoria_id] ? `<small>${esc(CATEGORIAS[c.categoria_id])} · </small>` : "";
  return `<article class="tarjeta">${badge(c.estado)}<p>${esc(c.texto)}</p><small>${cat}${esc(fecha(c.creado))} · comentario ${c.id}${autor ? ` · de ${esc(autor)}` : ""}</small>${acciones || ""}</article>`;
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

async function listar(titulo, filtro, vacio, conAutor) {
  vista.innerHTML = `<section><h1>${titulo}</h1><div id="zona"><p class="mensaje cargando">${TEXTOS.cargando}</p></div></section>`;
  const zona = document.getElementById("zona");
  try {
    const todos = (await api("/comentarios")) || [];
    const lista = todos.filter(filtro);
    const nombres = conAutor ? await nombresDeUsuarios() : {};
    zona.innerHTML = lista.length ? lista.map((c) => tarjeta(c, accionesDe(c), nombres[c.usuario_id])).join("") : `<p class="mensaje vacio">${vacio}</p>`;
  } catch (e) { mostrarError(zona, new Error(e.message.startsWith("Tu sesión") ? e.message : TEXTOS.error)); }
}
// Quién escribió cada comentario (GET /usuarios). Si falla, la pantalla sigue sin los nombres.
async function nombresDeUsuarios() {
  const nombres = {};
  try {
    for (const u of (await api("/usuarios")) || []) nombres[u.id ?? u.usuario_id] = u.nombre || u.login || "";
  } catch { /* sin nombres */ }
  return nombres;
}
function accionesDe(c) {
  const s = sesion();
  if (s && location.hash === "#/mis" && c.estado === "aprobado" && c.usuario_id === s.usuarioId) {
    return `<p class="acciones"><a class="boton" href="#/pago/${c.id}">Pagar para destacar</a></p>`;
  }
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
  return listar("Moderación", () => true, TEXTOS.vacioModeracion, true);
}
function nuevo() {
  const s = sesion(); if (!s) return pedirEntrada();
  formEntrar("Escribir un comentario",
    `<label>Tema<select name="categoria_id">${Object.entries(CATEGORIAS).map(([i, n]) => `<option value="${i}">${esc(n)}</option>`).join("")}</select></label>
     <label>Tu comentario<textarea name="texto" rows="5" maxlength="1000" required></textarea></label>
     <p><button type="button" id="ia-boton" class="secundario">Sugerir tema con IA</button>
        <small>Se envía solo lo que escribes aquí a un servicio de inteligencia artificial. <a href="privacidad.html">Más información</a></small></p>
     <div id="ia" role="status"></div>`,
    "Publicar", async (d) => {
      await api("/comentarios", { method: "POST", body: JSON.stringify({ texto: d.texto, categoria_id: Number(d.categoria_id) }) });
      location.hash = "#/mis";
      mostrarAviso("Listo: tu comentario quedó en revisión. Te avisaremos cuando un moderador lo revise.");
    });
  activarIA();
}

// El asistente (IA): lee el borrador, marca el tema y ofrece una versión más clara.
// Si no responde, el formulario sigue funcionando a mano.
function activarIA() {
  const boton = document.getElementById("ia-boton"), zona = document.getElementById("ia");
  boton.addEventListener("click", async () => {
    const f = document.getElementById("f");
    const texto = f.elements.texto.value.trim();
    if (texto.length < 5) { zona.innerHTML = `<p class="mensaje vacio">Escribe primero tu comentario y luego pide la sugerencia.</p>`; return; }
    boton.disabled = true;
    zona.innerHTML = `<p class="mensaje cargando">El asistente está leyendo tu comentario…</p>`;
    try {
      const r = await fetch(API + "/comentarios/sugerir", {
        method: "POST",
        headers: { "Content-Type": "application/json", Authorization: "Bearer " + sesion().token },
        body: JSON.stringify({ texto }),
      });
      const t = await r.text();
      if (!r.ok) throw new Error(t.trim() || "El asistente no está disponible en este momento. Puedes escribir tu comentario a mano.");
      const sug = JSON.parse(t);
      f.elements.categoria_id.value = String(sug.categoria_id);
      zona.innerHTML = `<p class="mensaje exito">Sugerimos el tema «${esc(CATEGORIAS[sug.categoria_id] || "")}». Ya lo marcamos; puedes cambiarlo.</p>`
        + (sug.texto ? `<p>Versión más clara:</p><blockquote>${esc(sug.texto)}</blockquote><button type="button" id="ia-usar" class="secundario">Usar esta versión</button>` : "");
      const usar = document.getElementById("ia-usar");
      if (usar) usar.addEventListener("click", () => { f.elements.texto.value = sug.texto; zona.innerHTML = `<p class="mensaje exito">Listo: usamos la versión más clara.</p>`; });
    } catch (e) {
      zona.innerHTML = `<p class="mensaje error">${esc(e instanceof TypeError ? "No pudimos conectar con el servidor. Revisa tu conexión." : e.message)}</p>`;
    } finally { boton.disabled = false; }
  });
}
function pedirEntrada() { vista.innerHTML = `<p class="mensaje vacio">Para ver esta pantalla, <a href="#/entrar">entra</a> o <a href="#/registro">crea tu cuenta</a>.</p>`; }

// ---- pago para destacar un comentario (la API responde 202 y el resultado llega después)
const dinero = (centavos) => (centavos / 100).toLocaleString("es-EC", { style: "currency", currency: "USD" });
const PRECIO = 500; // centavos; el mismo que cobra la API

// Anotación para la hoja: «Pago de prueba» es el título que exige la guía de pagos; es la única
// vez que aparece esa palabra a la vista, y avisa que no se cobra dinero real.
async function pago(id) {
  const s = sesion(); if (!s) return pedirEntrada();
  vista.innerHTML = `<section class="tarjeta pago"><h1>Pago de prueba</h1><div id="zona"><p class="mensaje cargando">Un momento…</p></div></section>`;
  const zona = document.getElementById("zona");
  let p = null;
  try { p = await api(`/comentarios/${id}/pago`); } catch { p = null; } // sin pago todavía
  if (p && p.estado === "pendiente") return esperarPago(id, zona);
  if (p && p.estado === "aprobado") return pagoListo(p, zona);
  let c = null;
  try { c = await api(`/comentarios/${id}`); } catch { c = null; } // si falla, el pago sigue igual
  formPago(id, zona, p && p.estado === "rechazado" ? p : null, c);
}

function formPago(id, zona, rechazado, comentario) {
  const origen = localStorage.getItem("origen");
  zona.innerHTML = `
    ${rechazado ? `<p class="mensaje error">Tu pago anterior fue rechazado: ${esc(rechazado.motivo || "la tarjeta fue rechazada")}. Puedes intentarlo con otra tarjeta.</p>` : ""}
    ${comentario ? `<blockquote>${esc(comentario.texto)}</blockquote>` : ""}
    <p>Destacar el comentario ${id} cuesta ${dinero(PRECIO)}. Aquí no se cobra dinero real: no escribas una tarjeta tuya.</p>
    <ul class="ejemplo">
      <li><code>4242 4242 4242 4242</code>: el pago queda aprobado.</li>
      <li><code>4000 0000 0000 0002</code>: el pago se rechaza.</li>
    </ul>
    <form id="fp">
      <label>Número de tarjeta<input name="tarjeta" inputmode="numeric" autocomplete="off" required></label>
      <label>Cupón (opcional)<input name="cupon" value="${origen ? esc(window.CONFIG.CUPON) : ""}" autocomplete="off"></label>
      <button type="submit">Pagar ${dinero(PRECIO)}</button>
    </form><div id="res"></div>`;
  const f = document.getElementById("fp"), res = document.getElementById("res");
  f.addEventListener("submit", async (ev) => {
    ev.preventDefault();
    const b = f.querySelector("button"); b.disabled = true;
    res.innerHTML = `<p class="mensaje cargando">Enviando tu pago…</p>`;
    const d = Object.fromEntries(new FormData(f));
    try {
      await api(`/comentarios/${id}/pago`, { method: "POST", body: JSON.stringify({ tarjeta: d.tarjeta, cupon: d.cupon.trim() }) });
      esperarPago(id, zona);
    } catch (e) { mostrarError(res, e); b.disabled = false; }
  });
}

// Con 202 el pago queda pendiente: se dice en texto y se revisa cada 3 segundos (y el aviso en vivo
// lo adelanta si llega antes).
function esperarPago(id, zona) {
  zona.innerHTML = `<p class="mensaje cargando" role="status">Pago pendiente. Estamos procesando tu pago; te avisaremos en cuanto termine.</p>`;
  clearInterval(sondeo);
  let intentos = 0;
  sondeo = setInterval(async () => {
    if (++intentos > 40) { clearInterval(sondeo); return; } // 2 minutos; luego llega por el aviso
    try {
      const p = await api(`/comentarios/${id}/pago`);
      if (!p || p.estado === "pendiente") return;
      clearInterval(sondeo);
      if (p.estado === "aprobado") pagoListo(p, zona); else formPago(id, zona, p);
    } catch { /* se reintenta en la siguiente vuelta */ }
  }, 3000);
}

function pagoListo(p, zona) {
  zona.innerHTML = `<p class="mensaje exito" role="status">Pago aprobado. Se cobraron ${dinero(p.monto_cobrado)}${p.cupon ? ` con el cupón ${esc(p.cupon)}` : ""}. Tu comentario ya está destacado.</p>
    <p><a class="boton" href="#/mis">Ver mis comentarios</a></p>`;
}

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

const RUTAS = { "#/": inicio, "#/registro": registro, "#/entrar": entrar, "#/comunidad": comunidad, "#/mis": mis, "#/nuevo": nuevo, "#/moderacion": moderacion, "#/reportes": reportes };
function rutas() {
  clearInterval(sondeo);
  if (location.hash === "#/salir") { salir(); location.hash = "#/"; return; }
  menu();
  const m = location.hash.match(/^#\/pago\/(\d+)$/);
  if (m) { pago(Number(m[1])); return; }
  (RUTAS[location.hash || "#/"] || inicio)();
}
window.addEventListener("hashchange", rutas);
conectarAvisos();
rutas();
