const FOCUSABLE_SELECTOR = 'button, [href], [tabindex]:not([tabindex="-1"])';

// Matches the overlay fade-out duration in style.css.
const FADE_OUT_MS = 300;

export function createModal({ id, titleId, onClose, className = "" }) {
  const previouslyFocused = document.activeElement;

  const overlay = document.createElement("div");
  overlay.id = id;

  const modal = document.createElement("div");
  modal.className = `tutorial-modal ${className}`;
  modal.setAttribute("role", "dialog");
  modal.setAttribute("aria-modal", "true");
  modal.setAttribute("aria-labelledby", titleId);
  modal.tabIndex = -1;

  overlay.appendChild(modal);
  document.body.appendChild(overlay);

  let closing = false;
  const close = () => {
    if (closing) return;
    closing = true;
    document.removeEventListener("keydown", onKeydown, true);
    overlay.classList.add("fade-out");

    const remove = () => {
      overlay.remove();
      if (onClose) onClose();
      if (previouslyFocused && typeof previouslyFocused.focus === "function") {
        previouslyFocused.focus();
      }
    };

    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      remove();
    } else {
      // Not transitionend: it never fires when the modal is closed while its
      // opening animation is still running.
      setTimeout(remove, FADE_OUT_MS);
    }
  };

  const onKeydown = (e) => {
    if (e.key === "Escape") {
      e.preventDefault();
      // The page's own Escape handling must not also close what is underneath.
      e.stopPropagation();
      close();
      return;
    }

    if (e.key === "Tab") {
      const focusables = Array.from(modal.querySelectorAll(FOCUSABLE_SELECTOR));
      const visible = focusables.filter(el => {
        return !el.classList.contains("hidden") && el.offsetParent !== null;
      });

      if (visible.length === 0) return;
      
      const first = visible[0];
      const last = visible[visible.length - 1];

      if (e.shiftKey && document.activeElement === first) {
        e.preventDefault();
        last.focus();
      } else if (!e.shiftKey && document.activeElement === last) {
        e.preventDefault();
        first.focus();
      }
    }
  };

  document.addEventListener("keydown", onKeydown, true);
  overlay.addEventListener("click", (e) => {
    if (e.target === overlay) close();
  });

  return { overlay, modal, close };
}
