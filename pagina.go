// Trilingual page (EN default, PT/ES selector, localStorage).
package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Edible Flowers Guide · ara1976</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 85% -10%,#fb923c33,transparent),#0b0f17;color:#e8edf5;min-height:100vh}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between;padding:22px clamp(16px,4vw,44px) 6px}
h1{font-size:clamp(26px,4.4vw,42px);margin:0;letter-spacing:-.02em}h1 .num{color:#fb923c}
.sub{color:#9fb0c7;margin:6px 0 0;font-size:clamp(14px,2vw,17px)}
.langs{display:flex;gap:6px;background:#141d2d;border:1px solid #26344c;border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:#9fb0c7;padding:7px 15px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:#fb923c;color:#0b0f17}
main{padding:18px clamp(16px,4vw,44px) 34px;max-width:1180px;margin:0 auto}
.card{background:linear-gradient(160deg,#16202f,#101826);border:1px solid #26344c;border-radius:22px;padding:22px;box-shadow:0 18px 44px #0008;backdrop-filter:blur(6px)}
.hero{text-align:center}.hero svg{max-width:100%;height:auto}.hero p{color:#fb923c;font-weight:700;margin:8px 0 0}
.form{display:grid;grid-template-columns:1fr 1fr;gap:14px;margin-top:4px}
label{display:flex;flex-direction:column;gap:7px;font-size:13px;font-weight:700;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em}
input,select{background:#0d1420;border:1px solid #2b3c58;color:#e8edf5;border-radius:13px;padding:12px 13px;font-size:16px;width:100%}
.actions{display:flex;flex-wrap:wrap;gap:11px;margin-top:18px}
button.go{background:#fb923c;color:#0b0f17;border:0;border-radius:999px;padding:13px 26px;font-size:16px;font-weight:800;cursor:pointer}
button.ghost{background:transparent;color:#fb923c;border:1.5px solid #fb923c;border-radius:999px;padding:12px 22px;font-size:15px;font-weight:700;cursor:pointer}
.note{margin-top:16px;background:#fb923c14;border:1px solid #fb923c55;border-radius:14px;padding:12px 15px;color:#d7e1ef;font-size:14px;text-align:left}
.danger{margin-top:16px;background:#3a1414;border:2px solid #f87171;border-radius:14px;padding:14px 16px;color:#fecaca;font-size:15px;font-weight:700;text-align:left}
h2{margin:0 0 14px;font-size:20px}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(158px,1fr));gap:12px}
.stat{background:#0d1420;border:1px solid #26344c;border-radius:16px;padding:14px}.stat b{display:block;font-size:24px;color:#fb923c;word-break:break-word}
.stat span{font-size:12px;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em;font-weight:700}
.warn{grid-column:1/-1;background:#2a1a12;border:1px solid #b4530955;border-radius:14px;padding:12px 15px;color:#fcd9b8}
footer{padding:0 clamp(16px,4vw,44px) 26px;color:#7286a0;font-size:13px;text-align:center}
.wrap{display:grid;grid-template-columns:1fr;gap:18px}.hero svg{width:min(420px,100%);height:auto}.form{grid-template-columns:repeat(auto-fit,minmax(180px,1fr))}body{background:radial-gradient(800px 500px at 50% -10%,#fb923c30,transparent),#120d0a}
</style></head><body>
<header><div><h1><span class="num">ara1976</span> <span id="t-title"></span></h1><p class="sub" id="t-subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<main><div class="wrap">
<section class="card hero"><svg viewBox="0 0 340 220" width="340" height="220" role="img" aria-label="flower petal plate"><circle cx="170" cy="110" r="86" fill="#16202f" stroke="#3a4a63" stroke-width="3"/><circle cx="170" cy="110" r="60" fill="#0d1420" stroke="#26344c" stroke-width="2"/><ellipse cx="170" cy="52" rx="17" ry="34" fill="#fb923c" opacity="0.9" transform="rotate(0 170 110)"/><ellipse cx="170" cy="52" rx="17" ry="34" fill="#f472b6" opacity="0.9" transform="rotate(45 170 110)"/><ellipse cx="170" cy="52" rx="17" ry="34" fill="#facc15" opacity="0.9" transform="rotate(90 170 110)"/><ellipse cx="170" cy="52" rx="17" ry="34" fill="#a78bfa" opacity="0.9" transform="rotate(135 170 110)"/><ellipse cx="170" cy="52" rx="17" ry="34" fill="#fb923c" opacity="0.9" transform="rotate(180 170 110)"/><ellipse cx="170" cy="52" rx="17" ry="34" fill="#f472b6" opacity="0.9" transform="rotate(225 170 110)"/><ellipse cx="170" cy="52" rx="17" ry="34" fill="#facc15" opacity="0.9" transform="rotate(270 170 110)"/><ellipse cx="170" cy="52" rx="17" ry="34" fill="#a78bfa" opacity="0.9" transform="rotate(315 170 110)"/><circle cx="170" cy="110" r="17" fill="#fde68a"/><circle cx="164" cy="104" r="3" fill="#b45309"/><circle cx="177" cy="112" r="3" fill="#b45309"/><circle cx="168" cy="118" r="3" fill="#b45309"/></svg><p id="t-hero"></p><div class="danger" id="t-note"></div></section>
<section class="card"><form class="form" id="form"></form>
<div class="actions"><button class="go" id="run"></button><button class="ghost" id="demo"></button></div></section>
</div>
<section class="card" style="margin-top:22px"><h2 id="t-result"></h2><div class="grid" id="out"></div></section>
</main><footer id="t-footer"></footer>
<script>
var I18N={"en": {"title": "Edible Flowers Guide", "subtitle": "Confirmed species, unsprayed source, small amounts", "hero": "The petal plate: eight petals around a golden centre", "note": "⚠ Only confirmed edible species grown without pesticides. Never florist, roadside or unidentified wild flowers. Caution with allergies — start tiny.", "run": "Check plate", "demo": "Load demo", "result": "Plate check", "footer": "Local and private · 127.0.0.1 only · zero dependencies", "f_flower": "Flower", "f_servings": "Servings", "f_source": "Source", "f_confirmed": "Species confirmed?", "f_allergy": "Allergy", "opt_nasturtium": "Nasturtium", "opt_calendula": "Calendula", "opt_pansy": "Pansy", "opt_hibiscus": "Hibiscus", "opt_lavender": "Lavender", "opt_zucchini_blossom": "Zucchini blossom", "opt_rose": "Rose", "opt_chamomile": "Chamomile", "opt_elderflower": "Elderflower", "opt_borage": "Borage", "opt_own_garden_no_spray": "Own garden, no spray", "opt_trusted_grower": "Trusted grower, food-grade", "opt_florist": "Florist", "opt_wild": "Wild, unidentified", "opt_roadside": "Roadside", "opt_confirmed": "Confirmed species", "opt_unconfirmed": "Not confirmed", "opt_none": "None known", "opt_asteraceae": "Asteraceae (daisy family)", "opt_pollen": "Pollen", "opt_other": "Other", "r_flower": "Flower", "r_verdict": "Verdict", "r_pieces_per_serving": "Pieces per serving", "r_pieces_total": "Pieces total", "r_flavour": "Flavour", "r_caution_level": "Caution level", "r_warnings": "Warnings", "v_ok_small_amounts": "OK in small amounts", "v_caution": "Caution — read warnings", "v_do_not_use": "DO NOT USE", "v_low": "Low", "v_moderate": "Moderate", "v_peppery": "Peppery, like watercress", "v_mildly_bitter": "Mildly bitter, saffron-like colour", "v_mild_grassy": "Mild, grassy, minty hint", "v_tart_cranberry": "Tart, cranberry-like", "v_floral_perfumed": "Floral, perfumed — a little goes far", "v_mild_squash": "Mild squash, delicate", "v_sweet_floral": "Sweet floral (remove bitter white base)", "v_apple_honey": "Apple and honey", "v_muscat_floral": "Muscat grape, floral", "v_cucumber": "Fresh cucumber", "w_only_confirmed": "Only eat confirmed edible species; ornamental lookalikes can be toxic.", "w_no_pesticides": "Source must be pesticide-free and food-grade; wash gently and shake dry.", "w_allergy_caution": "Allergy caution - start with a tiny amount and wait; stop if any reaction.", "w_florist_sprayed": "Florist flowers are sprayed and not food-grade - do not eat them.", "w_wild_misid": "Unidentified wild or roadside flowers - misidentification and pollution risk. Do not use.", "w_unconfirmed": "Species not confirmed - do not use until an expert or reliable guide confirms it.", "w_asteraceae_allergy": "This flower is in the Asteraceae family, matching the stated allergy - avoid.", "w_pollen_allergy": "Pollen allergy stated - petals carry pollen; extra caution or avoid.", "w_borage_occasional": "Borage contains trace pyrrolizidine alkaloids - occasional small amounts only.", "w_elderflower_cook": "Elderflower - use flowers only, cooked or infused; raw berries and stems are toxic.", "w_lavender_little": "Lavender is potent and can taste soapy - use very little.", "w_remove_parts": "Remove pistils, stamens and bitter bases; eat petals only unless the guide says otherwise."}, "pt": {"title": "Edible Flowers Guide", "subtitle": "Espécie confirmada, origem sem pesticida, pequenas quantidades", "hero": "O prato de pétalas: oito pétalas em volta de um centro dourado", "note": "⚠ Só espécies comestíveis confirmadas cultivadas sem pesticidas. Nunca flores de florista, beira de estrada ou silvestres não identificadas. Cautela com alergias — comece com pouquíssimo.", "run": "Conferir prato", "demo": "Carregar demo", "result": "Conferência do prato", "footer": "Local e privado · só 127.0.0.1 · zero dependências", "f_flower": "Flor", "f_servings": "Porções", "f_source": "Origem", "f_confirmed": "Espécie confirmada?", "f_allergy": "Alergia", "opt_nasturtium": "Capuchinha", "opt_calendula": "Calêndula", "opt_pansy": "Amor-perfeito", "opt_hibiscus": "Hibisco", "opt_lavender": "Lavanda", "opt_zucchini_blossom": "Flor de abobrinha", "opt_rose": "Rosa", "opt_chamomile": "Camomila", "opt_elderflower": "Flor de sabugueiro", "opt_borage": "Borragem", "opt_own_garden_no_spray": "Jardim próprio, sem spray", "opt_trusted_grower": "Produtor confiável, alimentício", "opt_florist": "Florista", "opt_wild": "Silvestre, não identificada", "opt_roadside": "Beira de estrada", "opt_confirmed": "Espécie confirmada", "opt_unconfirmed": "Não confirmada", "opt_none": "Nenhuma conhecida", "opt_asteraceae": "Asteraceae (família da margarida)", "opt_pollen": "Pólen", "opt_other": "Outra", "r_flower": "Flor", "r_verdict": "Veredito", "r_pieces_per_serving": "Peças por porção", "r_pieces_total": "Peças no total", "r_flavour": "Sabor", "r_caution_level": "Nível de cautela", "r_warnings": "Alertas", "v_ok_small_amounts": "OK em pequenas quantidades", "v_caution": "Cautela — leia os alertas", "v_do_not_use": "NÃO USE", "v_low": "Baixa", "v_moderate": "Moderada", "v_peppery": "Apimentado, como agrião", "v_mildly_bitter": "Levemente amargo, cor de açafrão", "v_mild_grassy": "Suave, herbáceo, toque de menta", "v_tart_cranberry": "Ácido, como cranberry", "v_floral_perfumed": "Floral, perfumado — pouco rende muito", "v_mild_squash": "Abobrinha suave, delicado", "v_sweet_floral": "Floral doce (retire a base branca amarga)", "v_apple_honey": "Maçã e mel", "v_muscat_floral": "Uva moscatel, floral", "v_cucumber": "Pepino fresco", "w_only_confirmed": "Só coma espécies comestíveis confirmadas; ornamentais parecidas podem ser tóxicas.", "w_no_pesticides": "A origem deve ser sem pesticidas e alimentícia; lave com delicadeza e seque.", "w_allergy_caution": "Cautela alérgica - comece com uma quantidade mínima e espere; pare se houver reação.", "w_florist_sprayed": "Flores de florista têm spray e não são alimentícias - não coma.", "w_wild_misid": "Flores silvestres não identificadas ou de beira de estrada - risco de erro e poluição. Não use.", "w_unconfirmed": "Espécie não confirmada - não use até um especialista ou guia confiável confirmar.", "w_asteraceae_allergy": "Esta flor é da família Asteraceae, a mesma da alergia declarada - evite.", "w_pollen_allergy": "Alergia a pólen declarada - pétalas carregam pólen; cautela extra ou evite.", "w_borage_occasional": "Borragem contém traços de alcaloides pirrolizidínicos - só pequenas quantidades ocasionais.", "w_elderflower_cook": "Flor de sabugueiro - use só as flores, cozidas ou em infusão; bagas cruas e caules são tóxicos.", "w_lavender_little": "Lavanda é potente e pode parecer sabão - use pouquíssimo.", "w_remove_parts": "Retire pistilos, estames e bases amargas; coma só as pétalas, salvo indicação contrária."}, "es": {"title": "Edible Flowers Guide", "subtitle": "Especie confirmada, origen sin pesticidas, pequeñas cantidades", "hero": "El plato de pétalos: ocho pétalos alrededor de un centro dorado", "note": "⚠ Solo especies comestibles confirmadas cultivadas sin pesticidas. Nunca flores de floristería, borde de carretera ni silvestres sin identificar. Cautela con alergias — empieza con muy poco.", "run": "Comprobar plato", "demo": "Cargar demo", "result": "Comprobación del plato", "footer": "Local y privado · solo 127.0.0.1 · cero dependencias", "f_flower": "Flor", "f_servings": "Porciones", "f_source": "Origen", "f_confirmed": "¿Especie confirmada?", "f_allergy": "Alergia", "opt_nasturtium": "Capuchina", "opt_calendula": "Caléndula", "opt_pansy": "Pensamiento", "opt_hibiscus": "Hibisco", "opt_lavender": "Lavanda", "opt_zucchini_blossom": "Flor de calabacín", "opt_rose": "Rosa", "opt_chamomile": "Manzanilla", "opt_elderflower": "Flor de saúco", "opt_borage": "Borraja", "opt_own_garden_no_spray": "Jardín propio, sin spray", "opt_trusted_grower": "Productor confiable, alimentario", "opt_florist": "Floristería", "opt_wild": "Silvestre, sin identificar", "opt_roadside": "Borde de carretera", "opt_confirmed": "Especie confirmada", "opt_unconfirmed": "No confirmada", "opt_none": "Ninguna conocida", "opt_asteraceae": "Asteraceae (familia de la margarita)", "opt_pollen": "Polen", "opt_other": "Otra", "r_flower": "Flor", "r_verdict": "Veredicto", "r_pieces_per_serving": "Piezas por porción", "r_pieces_total": "Piezas en total", "r_flavour": "Sabor", "r_caution_level": "Nivel de cautela", "r_warnings": "Avisos", "v_ok_small_amounts": "OK en pequeñas cantidades", "v_caution": "Cautela — lee los avisos", "v_do_not_use": "NO USAR", "v_low": "Baja", "v_moderate": "Moderada", "v_peppery": "Picante, como berro", "v_mildly_bitter": "Ligeramente amargo, color azafrán", "v_mild_grassy": "Suave, herbáceo, toque de menta", "v_tart_cranberry": "Ácido, como arándano rojo", "v_floral_perfumed": "Floral, perfumado — poco rinde mucho", "v_mild_squash": "Calabacín suave, delicado", "v_sweet_floral": "Floral dulce (retira la base blanca amarga)", "v_apple_honey": "Manzana y miel", "v_muscat_floral": "Uva moscatel, floral", "v_cucumber": "Pepino fresco", "w_only_confirmed": "Solo come especies comestibles confirmadas; las ornamentales parecidas pueden ser tóxicas.", "w_no_pesticides": "El origen debe ser sin pesticidas y alimentario; lava con delicadeza y seca.", "w_allergy_caution": "Cautela alérgica - empieza con una cantidad mínima y espera; para si hay reacción.", "w_florist_sprayed": "Las flores de floristería tienen spray y no son alimentarias - no las comas.", "w_wild_misid": "Flores silvestres sin identificar o de borde de carretera - riesgo de error y contaminación. No usar.", "w_unconfirmed": "Especie no confirmada - no usar hasta que un experto o guía confiable la confirme.", "w_asteraceae_allergy": "Esta flor es de la familia Asteraceae, la misma de la alergia declarada - evitar.", "w_pollen_allergy": "Alergia al polen declarada - los pétalos llevan polen; cautela extra o evitar.", "w_borage_occasional": "La borraja contiene trazas de alcaloides pirrolizidínicos - solo pequeñas cantidades ocasionales.", "w_elderflower_cook": "Flor de saúco - usa solo las flores, cocidas o en infusión; bayas crudas y tallos son tóxicos.", "w_lavender_little": "La lavanda es potente y puede saber a jabón - usa muy poco.", "w_remove_parts": "Retira pistilos, estambres y bases amargas; come solo los pétalos salvo indicación contraria."}};
var FIELDS=[{"id": "flower", "type": "select", "options": ["nasturtium", "calendula", "pansy", "hibiscus", "lavender", "zucchini_blossom", "rose", "chamomile", "elderflower", "borage"], "default": "nasturtium"}, {"id": "servings", "type": "number", "options": null, "default": 4}, {"id": "source", "type": "select", "options": ["own_garden_no_spray", "trusted_grower", "florist", "wild", "roadside"], "default": "own_garden_no_spray"}, {"id": "confirmed", "type": "select", "options": ["confirmed", "unconfirmed"], "default": "confirmed"}, {"id": "allergy", "type": "select", "options": ["none", "asteraceae", "pollen", "other"], "default": "none"}];
var lang=localStorage.getItem("ara1976-lang")||"en";
if(!I18N[lang])lang="en";
function t(k){return I18N[lang][k]||k;}
function buildForm(){
  var f=document.getElementById("form");f.innerHTML="";
  FIELDS.forEach(function(fd){
    var lab=document.createElement("label");lab.textContent=t("f_"+fd.id);
    var inp;
    if(fd.type==="select"){inp=document.createElement("select");
      fd.options.forEach(function(o){var op=document.createElement("option");op.value=o;op.textContent=t("opt_"+o);inp.appendChild(op);});
    }else{inp=document.createElement("input");inp.type="number";inp.step="any";}
    inp.id="in-"+fd.id;inp.value=fd.default;lab.appendChild(inp);f.appendChild(lab);
  });
}
function applyLang(){
  document.documentElement.lang=lang==="pt"?"pt-BR":lang;
  ["title","subtitle","hero","note","result","footer"].forEach(function(k){
    document.getElementById("t-"+k).textContent=t(k);});
  document.getElementById("run").textContent=t("run");
  document.getElementById("demo").textContent=t("demo");
  document.querySelectorAll(".langs button").forEach(function(b){
    b.classList.toggle("on",b.dataset.lang===lang);});
  var vals={};FIELDS.forEach(function(fd){var el=document.getElementById("in-"+fd.id);if(el)vals[fd.id]=el.value;});
  buildForm();
  FIELDS.forEach(function(fd){if(vals[fd.id]!==undefined)document.getElementById("in-"+fd.id).value=vals[fd.id];});
}
function fmt(v){
  if(Array.isArray(v))return v.map(function(x){return t("w_"+x)!==("w_"+x)?t("w_"+x):x;}).join(" ");
  if(v&&typeof v==="object")return Object.keys(v).map(function(k){return k.replace(/_/g," ")+": "+v[k];}).join(" · ");
  if(typeof v==="string"&&t("v_"+v)!==("v_"+v))return t("v_"+v);
  return String(v);
}
function render(data){
  var out=document.getElementById("out");out.innerHTML="";
  if(data.error){var e=document.createElement("div");e.className="warn";e.textContent=data.error;out.appendChild(e);return;}
  Object.keys(data).forEach(function(k){
    if(k==="warnings"&&(!data[k]||!data[k].length))return;
    var d=document.createElement("div");
    if(k==="warnings"){d.className="warn";d.textContent=t("r_warnings")+": "+fmt(data[k]);}
    else{d.className="stat";var b=document.createElement("b");b.textContent=fmt(data[k]);
      var s=document.createElement("span");s.textContent=t("r_"+k)!==("r_"+k)?t("r_"+k):k.replace(/_/g," ");
      d.appendChild(b);d.appendChild(s);}
    out.appendChild(d);
  });
}
function payload(){
  var p={};FIELDS.forEach(function(fd){var v=document.getElementById("in-"+fd.id).value;
    p[fd.id]=fd.type==="select"?v:Number(v);});return p;
}
document.getElementById("run").addEventListener("click",function(){
  fetch("/api/plate",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload())})
    .then(function(r){return r.json();}).then(render);
});
document.getElementById("demo").addEventListener("click",function(){
  fetch("/api/demo").then(function(r){return r.json();}).then(render);
});
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click",function(){lang=b.dataset.lang;
    localStorage.setItem("ara1976-lang",lang);applyLang();});
});
applyLang();
fetch("/api/demo").then(function(r){return r.json();}).then(render);
</script></body></html>
`
