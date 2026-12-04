const login_form = document.getElementById("login-form")
const panel = document.getElementById("panel")
const logout_button = document.getElementById("logout")
const login_status = document.getElementById("status")
const password_input = document.getElementById("password")
const pending_list = document.getElementById("pending-list")



const pendingMembers = ["Alex Kim", "Jordan Lee", "Sam Patel", "Riley Chen",
    "Morgan Davis", "Taylor Nguyen", "Casey Brown", "Jamie Garcia",
    "Drew Wilson", "Avery Martinez"];

function renderPendingMembersList(names) {
    pending_list.replaceChildren();
    for (const name of names) {
        const li = document.createElement("li");
        li.className = "pending-member";
        li.textContent = name;
        pending_list.append(li);
    }
}

//hide the login form and show the "logged in" panel if user is logged in, or vice versa
function show(loggedIn) {
    login_form.hidden = loggedIn;
    panel.hidden = !loggedIn;
}

// Check whether the login cookie is still valid.
async function checkLogin() {
    try {
        const res = await fetch("/api/admin/me");
        show(res.ok); //res.ok returns boolean
    } catch {
        show(false);
        login_status.textContent = "Can't reach the server.";
    }
}

login_form.addEventListener("submit", async (e) => {
    e.preventDefault();
    login_status.textContent = "";
    try {
        const res = await fetch("/api/admin/login", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ password: password_input.value }),
        });
        password_input.value = "";
        if (res.ok) { show(true); return; }
        login_status.textContent = (await res.json()).error;
    } catch (err) {
        console.error(err)
        login_status.textContent = "No connection. Try again.";
    }
});

logout_button.addEventListener("click", async () => {
    await fetch("/api/admin/logout", { method: "POST" });
    show(false);
});

checkLogin();
renderPendingMembersList(pendingMembers);
