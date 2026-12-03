const $ = (id) => document.getElementById(id);

function show(loggedIn) {
    $("login-form").hidden = loggedIn;
    $("panel").hidden = !loggedIn;
}

// Check whether the login cookie is still valid.
async function checkLogin() {
    try {
        const res = await fetch("/api/admin/me");
        show(res.ok);
    } catch {
        show(false);
        $("status").textContent = "Can't reach the server.";
    }
}

$("login-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    $("status").textContent = "";
    try {
        const res = await fetch("/api/admin/login", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ password: $("password").value }),
        });
        $("password").value = "";
        if (res.ok) { show(true); return; }
        $("status").textContent = (await res.json()).error;
    } catch {
        $("status").textContent = "No connection. Try again.";
    }
});

$("logout").addEventListener("click", async () => {
    await fetch("/api/admin/logout", { method: "POST" });
    show(false);
});

checkLogin();