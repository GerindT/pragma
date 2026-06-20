export function launchConfetti() {
  const colors = ["var(--color-brand)", "#FFD23F", "#06D6A0", "#FF3B3B", "#1f6feb", "var(--color-bg)"];
  for (let i = 0; i < 25; i++) {
    const piece = document.createElement("div");
    piece.className = "confetti-piece";
    piece.style.left = Math.random() * 100 + "%";
    piece.style.top = -(Math.random() * 20 + 10) + "px";
    piece.style.width = Math.random() * 8 + 6 + "px";
    piece.style.height = Math.random() * 8 + 6 + "px";
    piece.style.background = colors[Math.floor(Math.random() * colors.length)];
    piece.style.animationDelay = Math.random() * 0.5 + "s";
    piece.style.animationDuration = Math.random() * 1 + 2 + "s";
    document.body.appendChild(piece);
    setTimeout(() => piece.remove(), 3000);
  }
}
