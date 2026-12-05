// AyudaComún · pantalla «Reportes» (solo moderadores). Usa GraphQL: POST /graphql.
// Las dos consultas viven aquí, tal cual las recibe la API (ver docs/esquema.graphql).
// Este archivo se carga antes que app.js y usa sus piezas (vista, api, esc, sesion,
// ESTADOS, TEXTOS, mostrarError) solo cuando se abre la pantalla.

const CONSULTA_RESUMEN = "{ resumenPorEstado { estado total } }";
const CONSULTA_AUTORES =
  "{ topAutores(limite: 5) { nombre comentarios destacados recientes(limite: 1) { texto estado } } }";

// Manda una consulta y devuelve su "data". Los errores de HTTP (401, 403, red) ya
// vienen con mensaje en lenguaje de la persona desde api().
async function preguntar(consulta) {
  const r = await api("/graphql", { method: "POST", body: JSON.stringify({ query: consulta }) });
  if (!r || r.errors || !r.data) throw new Error(TEXTOS.errorReportes);
  return r.data;
}

async function reportes() {
  const s = sesion();
  if (!s || s.rol !== "moderador") {
    vista.innerHTML = `<p class="mensaje error">Esta pantalla es solo para moderadores.</p>`;
    return;
  }
  vista.innerHTML = `<section><h1>Reportes</h1><div id="zona"><p class="mensaje cargando">${TEXTOS.cargandoReportes}</p></div></section>`;
  const zona = document.getElementById("zona");
  try {
    const [resumen, autores] = await Promise.all([preguntar(CONSULTA_RESUMEN), preguntar(CONSULTA_AUTORES)]);
    const estados = resumen.resumenPorEstado;
    const personas = autores.topAutores;
    if (!estados.length && !personas.length) {
      zona.innerHTML = `<p class="mensaje vacio">${TEXTOS.vacioReportes}</p>`;
      return;
    }
    const filasEstado = estados
      .map((e) => `<tr><td>${esc(ESTADOS[e.estado] || e.estado)}</td><td>${e.total}</td></tr>`)
      .join("");
    const filasAutor = personas
      .map((p) => {
        const ultimo = p.recientes.length ? esc(p.recientes[0].texto) : "—";
        return `<tr><td>${esc(p.nombre)}</td><td>${p.comentarios}</td><td>${p.destacados}</td><td>${ultimo}</td></tr>`;
      })
      .join("");
    zona.innerHTML = `
      <h2>Comentarios por estado</h2>
      <table class="tabla-reporte"><thead><tr><th>Estado</th><th>Cantidad</th></tr></thead><tbody>${filasEstado}</tbody></table>
      <h2>Quiénes participan más</h2>
      <table class="tabla-reporte"><thead><tr><th>Persona</th><th>Comentarios</th><th>Destacados</th><th>Último comentario</th></tr></thead><tbody>${filasAutor}</tbody></table>`;
  } catch (e) {
    mostrarError(zona, new Error(e.message.startsWith("Tu sesión") ? e.message : TEXTOS.errorReportes));
  }
}
