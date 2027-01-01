const table = document.getElementById("scorecard");
const runningTotalRow = document.getElementById("running-total-row");
const runningTotalValue = document.getElementById("running-total-value");
const submitButton = document.getElementById("submit-scorecard-button");
const submitMessage = document.getElementById("submit-message");
const scorecardTitle = document.getElementById("scorecard-title");
const keypad = document.getElementById("keypad");
const eventName = document.getElementById("event-name");
const practiceDescription = document.getElementById("practice-description");
const clearButton = document.getElementById("clear-button");
const isPractice = new URLSearchParams(location.search).has("practice");

// The server handler must read these exact names from the JSON body (see docs/design.md)
const SUBMIT_URL = "/api/scorecards";
const FIELD_MEMBER_ID = "member_id";
const FIELD_EVENT_CODE = "event_code";
const FIELD_ENDS = "ends";

const NUM_ENDS = 6;
const ARROWS_PER_END = 5;
const TOTAL_ARROWS = NUM_ENDS * ARROWS_PER_END;
const STORAGE_KEY = isPractice ? "arrowscore.practice_draft" : "arrowscore.draft";
const SESSION_KEY = "arrowscore.session";

// ---- State -------------------------------------------------------------
// scores tracks the score symbols (tokens): "M", "1".."10", and "X" 
let scores = Array.from({ length: NUM_ENDS }, () => Array(ARROWS_PER_END).fill(null)); //creats a 2d array of all null
let current = { end: 0, arrow: 0 }; //tuple, tracks current cell user is focused on
const cells = []; // cells are the html <button> elements

// The home page saves { member_id, display_name, event_code } before sending the user here
// Returns null if nobody has joined yet
function loadSession() {
    try {
        const saved = JSON.parse(localStorage.getItem(SESSION_KEY));
        if (saved?.member_id && saved?.display_name && saved?.event_code) return saved;
    } catch (e) { /* missing or corrupt: treat as not joined */ }
    return null;
}
// if isPractice is true, use an empty session since there is no member or event.
const session = isPractice ? {} : loadSession();

function setKeypadVisible(is_visible) {
    keypad.hidden = !is_visible;
    document.body.classList.toggle('keypad-hidden', !is_visible);
    updateKeypadHeight()
}

//allows for scolling correct distance when cell is clicked
function updateKeypadHeight() {
    // offsetHeight is 0 when the keypad is hidden, so scrolling ignores it automatically
    document.documentElement.style.setProperty('--keypad-height', keypad.offsetHeight + 'px');
}

// ---- Build the table ---------------------------------------------------\
// dynamically builds HTML table with correct row and col nums
function buildTable() {
    for (let e = 0; e < NUM_ENDS; e++) {
        const row = document.createElement('tr');
        const label = document.createElement('th');
        label.className = 'end-label';
        label.textContent = e + 1;
        row.append(label);

        cells[e] = [];
        for (let a = 0; a < ARROWS_PER_END; a++) {
            const td = document.createElement('td');
            const cell = document.createElement('button');
            cell.type = 'button';
            cell.className = 'cell';
            cell.dataset.end = e; //dataset creates a data-* attribute for arbitrary info ignored by browser
            cell.dataset.arrow = a;
            td.append(cell);
            row.append(td);
            cells[e][a] = cell;
        }
        runningTotalRow.before(row);
    }
}

// ---- Render (state -> DOM) ---------------------------------------------

//display score tokens as the text of the html buttons
function render() {
    for (let e = 0; e < NUM_ENDS; e++) {
        for (let a = 0; a < ARROWS_PER_END; a++) {
            const cell = cells[e][a];
            const token = scores[e][a];
            cell.textContent = token ?? ''; //if score is null (nothing entered), display empty string
            cell.classList.toggle('current', e === current.end && a === current.arrow); //adds or removed 'current' CSS class
            cell.setAttribute('aria-label',
                `End ${e + 1}, arrow ${a + 1}: ${token ?? 'empty'}`);
        }
    }
    updateRunningTotal();
    saveDraft();
}

function updateRunningTotal() {
    runningTotalValue.textContent = calculateRunningTotal(scores);
}

// ---- Cursor + input ----------------------------------------------------

//counts cells left to right, top to bottom
//makes cursor math easier
function flatIndex() { return current.end * ARROWS_PER_END + current.arrow; }

function moveCursorBy(step) {
    current = moveCursor(current, step, ARROWS_PER_END, TOTAL_ARROWS);
}

function enterToken(token) {
    scores[current.end][current.arrow] = token;
    moveCursorBy(1);   // auto-advance (stays put on the last cell)
    render();
    cells[current.end][current.arrow].scrollIntoView({ block: 'nearest' }); //ensure auto-scrolling when auto-advancing to row beneath keyboard
}

function backspace() {
    // if the current cell has a value, clear it; otherwise step back and clear that one
    if (scores[current.end][current.arrow] === null) moveCursorBy(-1);
    scores[current.end][current.arrow] = null;
    render();
}

table.addEventListener('click', (event) => {
    const cell = event.target.closest('button.cell');
    if (!cell) return;
    setKeypadVisible(true);
    current = { end: Number(cell.dataset.end), arrow: Number(cell.dataset.arrow) };
    render();
    cell.scrollIntoView({ block: 'nearest' });
});

keypad.addEventListener('click', (event) => {
    const key = event.target.closest('button.key');
    if (!key) return;
    if (key.dataset.action === 'back') backspace();
    else if (key.dataset.action === 'hide') setKeypadVisible(false);
    else enterToken(key.dataset.token);
});

// ---- Draft caching (page reload / lost signal) -------------------------
function saveDraft() {
    try {
        localStorage.setItem(STORAGE_KEY, JSON.stringify({
            display_name: session.display_name, event_code: session.event_code, scores, current,
        }));
    } catch (e) { /* storage full or blocked (private mode): just skip caching */ }
}

function loadDraft() {
    try {
        const draft = JSON.parse(localStorage.getItem(STORAGE_KEY));
        const restored = restoreDraft(draft, session, NUM_ENDS, ARROWS_PER_END);
        if(restored){
            scores = restored.scores;
            current = restored.current ?? current;
        }
    } catch (e) { /* corrupt draft: start fresh */ }
}

// ---- Submit ------------------------------------------------------------
function showMessage(text, isSuccess) {
    submitMessage.textContent = text;
    submitMessage.classList.toggle('success', isSuccess);
}

submitButton.addEventListener('click', async () => {
    if (!isComplete(scores)) {
        showMessage('Fill in every arrow before submitting.', false);
        return;
    }

    const body = {
        [FIELD_MEMBER_ID]: session.member_id,
        [FIELD_EVENT_CODE]: session.event_code,
        [FIELD_ENDS]: collectEnds(scores),
    };

    submitButton.disabled = true; //prevents double-submitting while the request is in flight
    showMessage('Submitting...', false);

    try {
        const response = await fetch(SUBMIT_URL, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(body),
        });

        const { text, isSuccess } = messageForStatus(response.status);
        showMessage(text, isSuccess);
    } catch (error) {
        //fetch only throws on network failure (no signal, timeout, etc)
        showMessage('Could not reach the server. Check your connection and try again.', false);
    } finally {
        submitButton.disabled = false;
    }
});

// The scorecard works without the name, so failures are only logged.
async function showEventName() {
    try {
        const response = await fetch(`/api/events/${session.event_id}`);
        if (!response.ok) return;
        const event = await response.json();
        if (event.event_type === 'tournament') {
            eventName.textContent = event.details?.display_name ?? '';
        }
        eventName.style.display = "block";
    } catch (error) {
        console.error(error);
    }
}

clearButton.addEventListener("click", () => {
    if (!confirm("Clear scorecard?")) return;
    scores.forEach(end => end.fill(null));
    current = { end: 0, arrow: 0 };
    render(); // also saves the now-empty draft
});

// ---- Startup -----------------------------------------------------------
if (session === null) {
    location.replace("./"); // nobody has joined yet, so go to the home page
} else {
    const title = isPractice ? "Practice scorecard" : session.display_name + "'s scorecard";
    scorecardTitle.textContent = title;
    document.title = title;
    buildTable();
    loadDraft();
    updateKeypadHeight();
    render();
    if (isPractice) {
        submitButton.hidden = true;
        clearButton.hidden = false;
        practiceDescription.style.display = "flex";

    } else {
        showEventName();
    }
}