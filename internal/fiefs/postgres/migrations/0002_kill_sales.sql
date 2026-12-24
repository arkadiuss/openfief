-- A kill's third step (sales): the owner's sales that were open when it was given are to be cancelled, whatever happens to
-- the process that does it. Whether a kill reaches them is the order gateway's to say (Gateway.killSales). A kill without
-- the step has some left to look for, and it holds up neither the kill nor its clear.
ALTER TABLE fiefs.kill_step
    DROP CONSTRAINT kill_step_step_check,
    ADD CONSTRAINT kill_step_step_check CHECK (step IN ('told', 'finished', 'sales'));
