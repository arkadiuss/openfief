-- Whom an instance's watermark belongs to, once the instance is a market-data connector (docs/DESIGN.md D-93, D-123):
-- its watermark can name what the owner holds and what fiefs may trade. The repository of the image, who signed
-- it, and whether the grant approved each of the two when it last synced. When one of them no longer holds, the next sync
-- gets no watermark. Empty for every other connector, and until the first sync after this migration.
ALTER TABLE ingest.connector_instances ADD COLUMN watermark_repository text NOT NULL DEFAULT '';
ALTER TABLE ingest.connector_instances ADD COLUMN watermark_signer text NOT NULL DEFAULT '';
ALTER TABLE ingest.connector_instances ADD COLUMN watermark_market_data boolean NOT NULL DEFAULT false;
ALTER TABLE ingest.connector_instances ADD COLUMN watermark_fief_instruments boolean NOT NULL DEFAULT false;
