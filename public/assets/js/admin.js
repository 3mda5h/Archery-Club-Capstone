const login_form = document.getElementById("login-form")
const panel = document.getElementById("panel")
const logout_button = document.getElementById("logout")
const login_status = document.getElementById("status")
const password_input = document.getElementById("password")
const pending_list = document.getElementById("pending-list")

//confirmation dialog consts
const confirmDialog = document.getElementById("confirm-dialog");
const confirmName = document.getElementById("confirm-name");
const confirmdisplay_name = document.getElementById("confirm-display-name");
const confirmQuestion = document.getElementById("confirm-question");
const confirmAction = document.getElementById("confirm-action");
const confirmCancel = document.getElementById("confirm-cancel");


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

function openConfirmDialogue(member, action) { // action is "accept" or "reject"
    confirmName.textContent = member.name;
    confirmdisplay_name.textContent = member.display_name;
    confirmQuestion.textContent = `Are you sure you want to ${action} this member?`;
    confirmAction.textContent = action === "accept" ? "Accept" : "Reject";
    confirmAction.className = action === "accept" ? "confirm-accept" : "confirm-reject";
    confirmDialog.showModal();
}

confirmCancel.addEventListener("click", () => confirmDialog.close());
// Nothing is sent yet; for now this just closes the pop up.
confirmAction.addEventListener("click", () => confirmDialog.close());

function renderPendingMembersList(members) {
    pending_list.replaceChildren();
    for (const member of members) {
        const li = document.createElement("li");
        li.className = "pending-member";

        const text = document.createElement("div");
        text.className = "member-text";

        const name = document.createElement("span");
        name.className = "real-name";
        name.textContent = member.name;

        const display_name = document.createElement("span");
        display_name.className = "display-name";
        display_name.textContent = member.display_name;

        text.append(name, display_name);

        const approve = document.createElement("button");
        approve.type = "button";
        approve.className = "approve";
        approve.setAttribute("aria-label", "Approve " + member.name);
        approve.textContent = "✓";

        const reject = document.createElement("button");
        reject.type = "button";
        reject.className = "reject";
        reject.setAttribute("aria-label", "Reject " + member.name);
        reject.textContent = "✕";

        approve.addEventListener("click", () => openConfirmDialogue(member, "accept"));
        reject.addEventListener("click", () => openConfirmDialogue(member, "reject"));

        const actions = document.createElement("div");
        actions.className = "member-actions";
        actions.append(approve, reject);

        li.append(text, actions);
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
