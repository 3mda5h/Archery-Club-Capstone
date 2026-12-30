// Pure scoring logic for the scorecard page. Nothing in this file touches the
// page (no document, no globals), so it can be unit tested with Node.
// scorecard.js uses these functions in the browser.

// M is a miss (0), X is an inner ten (10), null means not entered yet (0).
function tokenToScore(token) {
    if (token === null || token === 'M') return 0;
    if (token === 'X') return 10;
    return Number(token);
}

// Adds up every arrow in the 2D grid of tokens.
function calculateRunningTotal(scores) {
    let total = 0;
    for (const end of scores) {
        for (const token of end) total += tokenToScore(token);
    }
    return total;
}

// true once every arrow has a value.
function isComplete(scores) {
    return !scores.flat().includes(null);
}

// The shape the server expects in the "ends" field.
function collectEnds(scores) {
    return scores.map(end => ({
        arrows: end.map(tokenToScore),
        total_x: end.filter(token => token === 'X').length,
    }));
}

// Returns the new cursor position, clamped to the first and last cell.
function moveCursor(current, step, arrowsPerEnd, totalArrows) {
    const flat = current.end * arrowsPerEnd + current.arrow + step;
    const clamped = Math.max(0, Math.min(totalArrows - 1, flat));
    return { end: Math.floor(clamped / arrowsPerEnd), arrow: clamped % arrowsPerEnd };
}

// Returns { scores, current } if the saved draft is usable, otherwise null.
function restoreDraft(draft, session, numEnds, arrowsPerEnd) {
    if (!draft) return null;
    if (draft.display_name !== session.display_name || draft.event_code !== session.event_code) return null;
    if (!Array.isArray(draft.scores) || draft.scores.length !== numEnds) return null;
    if (!draft.scores.every(end => Array.isArray(end) && end.length === arrowsPerEnd)) return null;
    return { scores: draft.scores, current: draft.current ?? null };
}

// Turns the server's HTTP status into the message shown under the button.
function messageForStatus(status) {
    if (status >= 200 && status < 300) return { text: 'Scorecard submitted!', isSuccess: true };
    if (status === 401) return { text: 'Wrong event code.', isSuccess: false };
    return { text: 'Something went wrong (error ' + status + '). Please try again.', isSuccess: false };
}

// Lets Node tests import this file. In the browser `module` doesn't exist, so this is skipped.
if (typeof module !== 'undefined') {
    module.exports = { tokenToScore, calculateRunningTotal, isComplete, collectEnds,
                       moveCursor, restoreDraft, messageForStatus };
}