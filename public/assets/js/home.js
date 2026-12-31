const joinForm = document.getElementById("join-form");
const memberSelect = document.getElementById("member");
const eventCodeInput = document.getElementById("event-code");
const statusMessage = document.getElementById("status");

const MEMBERS_URL = "/api/members"; // should return [{ id, display_name }, ...] (public names only)
const SESSION_KEY = "arrowscore.session"; // read by scorecard.js on the scorecard page
const SCORECARD_PAGE = "scorecard.html";
const CHECK_CODE_URL = "/api/events/check-code"
const joinButton = joinForm.querySelector("button[type=submit]");

const addMeDialog = document.getElementById("add-me-dialog");
const addMeForm = document.getElementById("add-me-form");
const openAddMe = document.getElementById("open-add-me");
const addMeCancel = document.getElementById("add-me-cancel");

const ADD_ME_URL = "/api/members/request";
const fullNameInput = document.getElementById("full-name");
const displayNameInput = document.getElementById("display-name");
const memberPasswordInput = document.getElementById("member-password");
const addMeSubmit = document.getElementById("add-me-submit");
const addMeStatus = document.getElementById("add-me-status");

let addMeController = null;


openAddMe.addEventListener("click", () => addMeDialog.showModal());
addMeCancel.addEventListener("click", () => addMeDialog.close());

addMeForm.addEventListener("submit", async (e) => {
    e.preventDefault();
    const controller = new AbortController();
    addMeController = controller;
    let timedOut = false;
    const timer = setTimeout(() => {
        timedOut = true;
        controller.abort();
    }, 10000); // give up after 10 seconds

    setAddMeStatus("Submitting...");
    addMeSubmit.disabled = true; // stops double taps sending it twice
    try {
        const response = await fetch(ADD_ME_URL, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({
                full_name: fullNameInput.value,
                display_name: displayNameInput.value,
                password: memberPasswordInput.value,
            }),
            signal: controller.signal, 
        });
        if (!response.ok) {
            const body = await response.json().catch((err) => {
                if (err.name === "AbortError") throw err; // let the outer catch handle it
                return {}; // body wasn't JSON, so fall back to the generic message
            });
            setAddMeStatus(body.error ?? "Something went wrong. Try again.", true);
            return; // keep the dialog open so they can fix it
        }
        addMeDialog.close();
        showStatus("Thanks! An officer will approve your request.", true);
    } catch (err) {
        if (err.name === "AbortError" && !timedOut) return;
        console.error(err);
        setAddMeStatus(
            timedOut
                ? "The request timed out but may already have been saved. If a retry says the name is taken, contact an officer to confirm"
                : "No connection. Try again.",
            true,
        );
    } finally { //runs no matter what (even if try or catch return)
        clearTimeout(timer);
        addMeSubmit.disabled = false;
    }
});

function showStatus(text, ok = false) {
    statusMessage.style.display = "block";
    statusMessage.textContent = text;
    statusMessage.classList.toggle("ok", ok);
}

function setAddMeStatus(text, isError = false) {
    addMeStatus.textContent = text;
    addMeStatus.classList.toggle("error", isError);
}

// Fires however the dialog closes (Cancel, Escape, or submit), so the
// fields, including the password, are always cleared.
addMeDialog.addEventListener("close", () => {
    addMeController?.abort(); // cancels any request still in flight
    addMeForm.reset();
    setAddMeStatus("");
    addMeSubmit.disabled = false;
    fullNameInput.setCustomValidity("");
});

// the name chosen last time, so user doesn't have to re-select
function loadSavedMemberId(){
    try{
        return JSON.parse(localStorage.getItem(SESSION_KEY))?.member_id ?? null;
    } catch(e){
        return null; // missing or corrupt
    }
}

async function loadMembers() {
    const response = await fetch(MEMBERS_URL);
    if (!response.ok) throw new Error(`Member list request failed: ${response.status}`);
    return response.json();
}

function fillMemberSelect(members, saved_id) {
    if (members.length === 0) {
        memberSelect.replaceChildren(new Option("No names yet. Add yours below!", ""));
        
        return; // stays disabled
    }
    const sorted = [...members].sort((a, b) => a.display_name.localeCompare(b.display_name));
    
    // Shown until a name is picked, but can't be chosen from the list. Its
    // empty value still makes `required` block submitting without a choice.
    //new Option(text, value) sets the text safely, so a name can't inject HTML
    const placeholder = new Option("Choose your name", "", true, true);
    placeholder.disabled = true;
    placeholder.hidden = true;
    memberSelect.replaceChildren(placeholder); // also clears "Loading names..."
    for (const member of sorted) {
        memberSelect.add(new Option(member.display_name, member.id));
    }
    if (saved_id !== null && sorted.some(member => member.id === saved_id)) {
        memberSelect.value = String(saved_id);
    }
    memberSelect.disabled = false;
}

function checkFullName() {
    const words = fullNameInput.value.trim().split(/\s+/).filter(Boolean);
    // Exactly one word is the error case. An empty field is left to `required`.
    fullNameInput.setCustomValidity(
        words.length === 1 ? "Please enter your full name." : ""
    );
}
fullNameInput.addEventListener("input", checkFullName);
addMeSubmit.addEventListener("click", checkFullName); // re-check just before the browser validates

joinForm.addEventListener("submit", async (event) => {
    event.preventDefault(); //stay on this page so we can save the choice first
    
    // prevent joining event with empty event code 
    const event_code = eventCodeInput.value.trim().toUpperCase();
    if (event_code === "") {
        showStatus("Please enter the event code.");
        return;
    }

    //don't join an event with no member selected
    if (memberSelect.disabled) return;

    let event_id;
    showStatus("Checking code...", true);
    joinButton.disabled = true; // stops double taps
    try {
        const response = await fetch(CHECK_CODE_URL, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ event_code }),
            signal: AbortSignal.timeout(10000), // give up after 10 seconds
        });
        if (response.status === 401) {
            showStatus("Invalid event code.");
            return;
        }
        if (!response.ok) {
            showStatus("Something went wrong. Please try again.");
            return;
        }
        //The {} is destructuring: it pulls a property out of an object by name
        //same as 'const data = await response.json(); event_id = data.event_id;'
        ({ event_id } = await response.json());
    } catch (e) {
        showStatus("Could not reach the server. Check your connection and try again.");
        return;
    } finally {
        joinButton.disabled = false;
    }

    try {
        localStorage.setItem(SESSION_KEY, JSON.stringify({
            member_id: Number(memberSelect.value),
            display_name: memberSelect.selectedOptions[0].textContent,
            event_code,
            event_id
        }));
    } catch (e) {
        showStatus("Couldn't save your choice. If you're in private browsing mode, turn it off and try again.");
        return;
    }
    location.href = SCORECARD_PAGE;
});

// ---- Startup -----------------------------------------------------------
(async () => {
    try {
        fillMemberSelect(await loadMembers(), loadSavedMemberId());
    } catch (e) {
        console.error(e);
        memberSelect.replaceChildren(new Option("Names unavailable", ""));
        showStatus("Couldn't load the list of names. Check your connection and reload the page.");
    }
})();