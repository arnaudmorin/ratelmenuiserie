// Full-screen photo viewer for project pages. Without JavaScript, the photo
// links simply open the large image.
(function () {
  "use strict";
  var gallery = document.querySelector("[data-lightbox]");
  if (!gallery || typeof HTMLDialogElement !== "function") return;

  var links = Array.prototype.slice.call(gallery.querySelectorAll("a"));
  var current = 0;

  var dialog = document.createElement("dialog");
  dialog.className = "lightbox";
  dialog.setAttribute("aria-label", "Photo en grand");
  var img = document.createElement("img");
  img.alt = "";
  var count = document.createElement("p");
  count.className = "lb-count";
  dialog.appendChild(img);
  dialog.appendChild(count);

  function button(cls, label, text, fn) {
    var b = document.createElement("button");
    b.type = "button";
    b.className = cls;
    b.setAttribute("aria-label", label);
    b.textContent = text;
    b.addEventListener("click", fn);
    dialog.appendChild(b);
  }
  button("lb-close", "Fermer", "×", function () { dialog.close(); });
  if (links.length > 1) {
    button("lb-prev", "Photo précédente", "‹", function () { show(current - 1); });
    button("lb-next", "Photo suivante", "›", function () { show(current + 1); });
  }
  document.body.appendChild(dialog);

  function show(i) {
    current = (i + links.length) % links.length;
    img.src = links[current].href;
    img.alt = links[current].querySelector("img").alt;
    count.textContent = links.length > 1 ? (current + 1) + " / " + links.length : "";
  }

  links.forEach(function (a, i) {
    a.addEventListener("click", function (e) {
      if (e.metaKey || e.ctrlKey || e.shiftKey) return;
      e.preventDefault();
      show(i);
      dialog.showModal();
    });
  });

  dialog.addEventListener("keydown", function (e) {
    if (e.key === "ArrowLeft") show(current - 1);
    if (e.key === "ArrowRight") show(current + 1);
  });
  // A click on the dark background, outside the photo, closes the viewer.
  dialog.addEventListener("click", function (e) {
    if (e.target === dialog) dialog.close();
  });

  // Swipe on touch screens.
  var startX = null;
  dialog.addEventListener("touchstart", function (e) { startX = e.touches[0].clientX; }, { passive: true });
  dialog.addEventListener("touchend", function (e) {
    if (startX === null) return;
    var dx = e.changedTouches[0].clientX - startX;
    if (Math.abs(dx) > 50) show(current + (dx < 0 ? 1 : -1));
    startX = null;
  });
})();
