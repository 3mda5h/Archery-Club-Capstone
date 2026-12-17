const { test } = require('node:test');
const assert = require('node:assert/strict');
const {
    tokenToScore, calculateRunningTotal, isComplete,
    collectEnds, moveCursor, restoreDraft, messageForStatus,
} = require('../../public/assets/js/scoring.js');

const emptyGrid = () => Array.from({ length: 6 }, () => Array(5).fill(null));
const filledGrid = (token) => Array.from({ length: 6 }, () => Array(5).fill(token));
const session = { display_name: 'emily', event_code: 'abc' };
const draftWith = (overrides) => ({ display_name: 'emily', event_code: 'abc', scores: emptyGrid(), ...overrides });

// ---- tokenToScore ----
test('tokenToScore: null and M are 0', () => {
    assert.equal(tokenToScore(null), 0);
    assert.equal(tokenToScore('M'), 0);
});

test('tokenToScore: numbers 1-10 are their face value', () => {
    for (let n = 1; n <= 10; n++) assert.equal(tokenToScore(String(n)), n);
});

test('tokenToScore: X and 10 score the same', () => {
    assert.equal(tokenToScore('X'), tokenToScore('10'));
    assert.equal(tokenToScore('X'), 10);
});

// ---- calculateRunningTotal ----
test('running total: M and empty cells count 0', () => {
    assert.equal(calculateRunningTotal([['X', 'M', null], ['5', '10', '1']]), 26);
});

test('running total: perfect card is 300', () => {
    assert.equal(calculateRunningTotal(filledGrid('X')), 300);
});

test('running total: all misses is 0', () => {
    assert.equal(calculateRunningTotal(filledGrid('M')), 0);
});

test('running total: empty grid is 0', () => {
    assert.equal(calculateRunningTotal(emptyGrid()), 0);
});

test('running total: no ends is 0', () => {
    assert.equal(calculateRunningTotal([]), 0);
});

test('running total: partially filled card ignores empty cells', () => {
    const grid = emptyGrid();
    grid[0][0] = '9';
    grid[0][1] = 'X';
    grid[3][2] = '4';
    assert.equal(calculateRunningTotal(grid), 23);
});

// ---- isComplete ----
test('isComplete is false while any cell is empty', () => {
    assert.equal(isComplete([['M', 1], [2, null]]), false);
    assert.equal(isComplete([['M', 1], [2, 'X']]), true);
});

test('isComplete: full and empty grids', () => {
    assert.equal(isComplete(filledGrid('M')), true);
    assert.equal(isComplete(emptyGrid()), false);
});

// ---- collectEnds ----
test('collectEnds converts tokens and counts X per end', () => {
    assert.deepEqual(collectEnds([['X', 'M', '5']]), [{ arrows: [10, 0, 5], total_x: 1 }]);
});

test('collectEnds: multiple ends', () => {
    assert.deepEqual(collectEnds([['X', 'X', '9'], ['1', '2', '3']]), [
        { arrows: [10, 10, 9], total_x: 2 },
        { arrows: [1, 2, 3], total_x: 0 },
    ]);
});

test('collectEnds: 10 scores 10 but is not an X', () => {
    assert.deepEqual(collectEnds([['10', 'X']]), [{ arrows: [10, 10], total_x: 1 }]);
});

test('collectEnds: full card has one entry per end', () => {
    assert.equal(collectEnds(filledGrid('5')).length, 6);
});

// ---- moveCursor ----
test('moveCursor wraps to the next end', () => {
    assert.deepEqual(moveCursor({ end: 0, arrow: 4 }, 1, 5, 30), { end: 1, arrow: 0 });
});

test('moveCursor clamps at both ends of the card', () => {
    assert.deepEqual(moveCursor({ end: 0, arrow: 0 }, -1, 5, 30), { end: 0, arrow: 0 });
    assert.deepEqual(moveCursor({ end: 5, arrow: 4 }, 1, 5, 30), { end: 5, arrow: 4 });
});

test('moveCursor: stepping back from the start of an end goes to the previous end', () => {
    assert.deepEqual(moveCursor({ end: 2, arrow: 0 }, -1, 5, 30), { end: 1, arrow: 4 });
});

test('moveCursor: moves within an end', () => {
    assert.deepEqual(moveCursor({ end: 1, arrow: 1 }, 1, 5, 30), { end: 1, arrow: 2 });
});

// ---- restoreDraft ----
test('restoreDraft rejects a draft saved for someone else', () => {
    assert.equal(restoreDraft(draftWith({ display_name: 'george' }), session, 6, 5), null);
});

test('restoreDraft accepts a matching draft', () => {
    assert.deepEqual(restoreDraft(draftWith({}), session, 6, 5), { scores: emptyGrid(), current: null });
});

test('restoreDraft: null draft', () => {
    assert.equal(restoreDraft(null, session, 6, 5), null);
});

test('restoreDraft: different event code', () => {
    assert.equal(restoreDraft(draftWith({ event_code: 'other' }), session, 6, 5), null);
});

test('restoreDraft: wrong number of ends', () => {
    assert.equal(restoreDraft(draftWith({ scores: emptyGrid().slice(0, 5) }), session, 6, 5), null);
});

test('restoreDraft: wrong arrows per end', () => {
    const bad = emptyGrid();
    bad[2] = [null, null, null];
    assert.equal(restoreDraft(draftWith({ scores: bad }), session, 6, 5), null);
});

test('restoreDraft: missing scores', () => {
    assert.equal(restoreDraft(draftWith({ scores: undefined }), session, 6, 5), null);
});

test('restoreDraft: keeps the saved cursor position', () => {
    const result = restoreDraft(draftWith({ current: { end: 2, arrow: 3 } }), session, 6, 5);
    assert.deepEqual(result.current, { end: 2, arrow: 3 });
});

// ---- messageForStatus ----
test('messageForStatus: 201 is success', () => {
    assert.equal(messageForStatus(201).isSuccess, true);
});

test('messageForStatus: any 2xx is success', () => {
    assert.equal(messageForStatus(200).isSuccess, true);
    assert.equal(messageForStatus(299).isSuccess, true);
});

test('messageForStatus: 401 means wrong event code', () => {
    assert.equal(messageForStatus(401).text, 'Wrong event code.');
});

test('messageForStatus: other failures show the status code', () => {
    for (const status of [400, 500, 503]) {
        const result = messageForStatus(status);
        assert.equal(result.isSuccess, false);
        assert.match(result.text, new RegExp(String(status)));
    }
});