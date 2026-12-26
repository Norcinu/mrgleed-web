/*
document.addEventListener("DOMContentLoaded", () => {
    const userMenu = document.querySelector(".user-menu");
    if (!userMenu) 
        return;

    document.addEventListener("Click", (event) => {
        if (userMenu.open && !userMenu.contains(event.target)) {
            userMenu.open = false;
        }

        document.addEventListener("keydown", (event) => {
            if (event.key === "Escape" && userMenu.open) {
                userMenu.open = false;
                const summary = userMenu.querySelector("summary");
                if (summary)
                    summary.focus();
            }
        });
    });
});
*/

document.addEventListener("click", (event) => {
  document.querySelectorAll("details.user-menu[open]").forEach((menu) => {
    if (!menu.contains(event.target)) {
      menu.removeAttribute("open");
    }
  });
});

document.addEventListener("keydown", (event) => {
  if (event.key !== "Escape") return;
  document.querySelectorAll("details.user-menu[open]").forEach((menu) => {
    menu.removeAttribute("open");
    const summary = menu.querySelector("summary");
    if (summary) summary.focus();
  });
});
