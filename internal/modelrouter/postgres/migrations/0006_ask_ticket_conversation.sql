-- The conversation a question's ticket serves (D-231): a digest of the messages of the question's latest call and how
-- many it held, '' and 0 before its first. Every later call of the question must start with those messages. A SHA-256
-- digest in lower-case hex, never a message's text.
ALTER TABLE modelrouter.ask_tickets
    ADD COLUMN conversation text NOT NULL DEFAULT '' CHECK (conversation = '' OR conversation ~ '^[0-9a-f]{64}$'),
    ADD COLUMN conversation_messages integer NOT NULL DEFAULT 0 CHECK (conversation_messages >= 0);
