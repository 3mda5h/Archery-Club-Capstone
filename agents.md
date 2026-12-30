# Archery Club Capstone Project Context

Last updated 12/29/2026

This project is a scoring webapp and database for a university archery club

Usage context:
- Primarily used by college students on varying mobile devices. Therefore, it needs work on all common mobile operating systems, browsers, and screen sizes
- Will mostly be used outdoors in conditions where the cellular connection is not super fast/reliable. Therefore, the pages must be lightweight, caching should be used whenever logical, and communication with the server must be efficient + generous retries
- Will be used to enter raw arrow scores during competitions. Therefore, it must be very intuitive and easy to use to avoid disrupting competitions.

Competition context:
- There are multiple types of competitions and some of them are long term/cumulative, while others are just 1 or 2 days
- Submitted scores are tracked per-event and per-user so the user's average can be calculated and so they can look back on their history of scorecards
- There will be public leaderboards for each competition

Security context:
- The web app does NOT have individual user accounts to reduce friction. Instead, users select their name from a drop down of known approved users, and submit their scores using an event code told to them at practice.
- All password checking should be IP rate-limited to avoid bot bruteforce. Currently, not all password checking is rate-limited since there is no real user data in the production database. Also, the existing rate-limiting counters are also stored in vercel memory rather than the DB. Proper rate limiting will be implemented later.  
- Submission to the database will only be allowed when an admin opens submissions for a specific event. This is currently not the case.
- The website is intended to be internal to the club and will not show up in search engines. Club members will be told the url. 
- Member full names will not be shown on any public pages or APIs. Only user-chosen display names are shown.

Admin context:
- The app has an admin page only accessible to club officers via a separate admin password. Admins should be assumed to be non-technical with no access to or understanding of the codebase. Therefore, everything they would reasonably want to change (security settings, competition variables, approved users, etc) needs be configurable via intuitive UI

Architecture & tech stack context
- Free-tier Supabase hosts the relational database
- Free-tier Vercel hosts the webserver
- Currently the admin password, database url, and member add password are all env variables in vercel. They should be moved to the db at some point.
- Webserver backend is golang
- Front end is (currently) all vanilla HTML, CSS, js. Might switch to a framework (svelte?) for admin page
