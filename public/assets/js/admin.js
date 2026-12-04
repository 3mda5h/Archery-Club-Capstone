const login_form = document.getElementById("login-form")
const panel = document.getElementById("panel")
const logout_button = document.getElementById("logout")
const login_status = document.getElementById("status")
const password_input = document.getElementById("password")
const pending_list = document.getElementById("pending-list")


// Placeholder data, to be replaced by a fetch from the server later.
const pendingMembers = [
    { name: "Alex Kim", display_name: "bullseye_alex" },
    { name: "Jordan Lee", display_name: "quiverfull" },
    { name: "Sam Patel", display_name: "robin_hoodie" },
    { name: "Riley Chen", display_name: "fletch_n_chill" },
    { name: "Morgan Davis", display_name: "arrowhead" },
    { name: "Taylor Nguyen", display_name: "nock_nock" },
    { name: "Casey Brown", display_name: "gold_digger" },
    { name: "Jamie Garcia", display_name: "straight_shooter" },
    { name: "Drew Wilson", display_name: "draw_weight" },
    { name: "Avery Martinez", display_name: "limbo_champ" },
];

function renderPendingMembersList(members) {
    pending_list.replaceChildren();
    for (const member of members) {
        const li = document.createElement("li");
        li.className = "pending-member";
        const name_span = document.createElement("span");
        name_span.textContent = member.name;
        const display_name_span = document.createElement("span");
        display_name_span.textContent = member.display_name;
        display_name_span.className = "display-name"
        li.append(name_span, display_name_span)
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
