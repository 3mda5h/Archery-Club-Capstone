const loginForm = document.getElementById("login-form")
const panel = document.getElementById("panel")
const logoutButton = document.getElementById("logout")
const loginStatus = document.getElementById("status")
const passwordInput = document.getElementById("password")
const pendingList = document.getElementById("pending-list")

//confirmation dialog consts
const confirmDialog = document.getElementById("confirm-dialog");
const confirmName = document.getElementById("confirm-name");
const confirmdisplay_name = document.getElementById("confirm-display-name");
const confirmQuestion = document.getElementById("confirm-question");
const confirmAction = document.getElementById("confirm-action");
const confirmCancel = document.getElementById("confirm-cancel");


function openConfirmDialogue(member, action) { // action is "accept" or "reject"
    confirmName.textContent = member.full_name;
    confirmdisplay_name.textContent = member.display_name;
    confirmQuestion.textContent = `Are you sure you want to ${action} this member?`;
    confirmAction.textContent = action === "accept" ? "Accept" : "Reject";
    confirmAction.className = action === "accept" ? "confirm-accept" : "confirm-reject";
    confirmDialog.showModal();
}

confirmCancel.addEventListener("click", () => confirmDialog.close());
// Nothing is sent yet; for now this just closes the pop up.
confirmAction.addEventListener("click", () => confirmDialog.close());

async function loadPendingMembers() {
    try {
        const res = await fetch("/api/admin/pending");
        if (res.status === 401) { show(false); return; } // login expired
        if (!res.ok) { loginStatus.textContent = "Couldn't load pending members."; return; }
        renderPendingMembersList(await res.json());
    } catch (err) {
        console.error(err);
        loginStatus.textContent = "No connection. Try again.";
    }
}


function renderPendingMembersList(members) {
    pendingList.replaceChildren();
    for (const member of members) {
        const li = document.createElement("li");
        li.className = "pending-member";

        const text = document.createElement("div");
        text.className = "member-text";

        const name = document.createElement("span");
        name.className = "real-name";
        name.textContent = member.full_name;

        const display_name = document.createElement("span");
        display_name.className = "display-name";
        display_name.textContent = member.display_name;

        text.append(name, display_name);

        const approve = document.createElement("button");
        approve.type = "button";
        approve.className = "approve";
        approve.setAttribute("aria-label", "Approve " + member.full_name);
        approve.textContent = "✓";

        const reject = document.createElement("button");
        reject.type = "button";
        reject.className = "reject";
        reject.setAttribute("aria-label", "Reject " + member.full_name);
        reject.textContent = "✕";

        approve.addEventListener("click", () => openConfirmDialogue(member, "accept"));
        reject.addEventListener("click", () => openConfirmDialogue(member, "reject"));

        const actions = document.createElement("div");
        actions.className = "member-actions";
        actions.append(approve, reject);

        li.append(text, actions);
        pendingList.append(li);
    }
}

//hide the login form and show the "logged in" panel if user is logged in, or vice versa
function show(loggedIn) {
    loginForm.hidden = loggedIn;
    panel.hidden = !loggedIn;
    if (loggedIn) loadPendingMembers();
    else pendingList.replaceChildren(); // don't leave names in the page after logout
}

// Check whether the login cookie is still valid.
async function checkLogin() {
    try {
        const res = await fetch("/api/admin/me");
        show(res.ok); //res.ok returns boolean
    } catch {
        show(false);
        loginStatus.textContent = "Can't reach the server.";
    }
}

loginForm.addEventListener("submit", async (e) => {
    e.preventDefault();
    loginStatus.textContent = "";
    try {
        const res = await fetch("/api/admin/login", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ password: passwordInput.value }),
        });
        passwordInput.value = "";
        if (res.ok) { show(true); return; }
        loginStatus.textContent = (await res.json()).error;
    } catch (err) {
        console.error(err)
        loginStatus.textContent = "No connection. Try again.";
    }
});

logoutButton.addEventListener("click", async () => {
    logoutButton.disabled = true;
    try {
        const res = await fetch("/api/admin/logout", { method: "POST" });
        if (!res.ok) {
            loginStatus.textContent = "Couldn't log out. Try again.";
            return; // the panel stays visible so they can retry
        }
        show(false);
    } catch (err) {
        console.error(err);
        loginStatus.textContent = "No connection. Couldn't log out. Try again.";
    } finally {
        logoutButton.disabled = false;
    }
});

checkLogin();