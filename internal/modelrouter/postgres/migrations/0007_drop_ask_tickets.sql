-- The core runs the Ask box's whole conversation (D-231), so no question needs an admission ticket any more: the core
-- counts a question's own calls as it makes them. The table held only the tickets of questions of the last few minutes.
DROP TABLE modelrouter.ask_tickets;
