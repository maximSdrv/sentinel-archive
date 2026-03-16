-- Create "suppressions" table
CREATE TABLE "suppressions" (
  "id" bigserial NOT NULL,
  "created_at" timestamptz NULL,
  "updated_at" timestamptz NULL,
  "deleted_at" timestamptz NULL,
  "record_id" text NULL,
  "jammer_id" text NULL,
  "source_id" text NULL,
  "alarm_classes" text[] NULL,
  "alarm_ids" text[] NULL,
  "channels" text[] NULL,
  "started_at" timestamptz NULL,
  "ended_at" timestamptz NULL,
  "attempt_count" bigint NULL,
  PRIMARY KEY ("id")
);
-- Create index "idx_suppressions_deleted_at" to table: "suppressions"
CREATE INDEX "idx_suppressions_deleted_at" ON "suppressions" ("deleted_at");

-- Create "track_mappings" table
CREATE TABLE "track_mappings" (
  "id" bigserial NOT NULL,
  "created_at" timestamptz NULL,
  "updated_at" timestamptz NULL,
  "deleted_at" timestamptz NULL,
  "stable_unit_id" text NOT NULL,
  "detector_id" text NOT NULL,
  "device_id" text NOT NULL,
  "first_seen" timestamptz NOT NULL,
  "last_seen" timestamptz NOT NULL,
  PRIMARY KEY ("id")
);
CREATE UNIQUE INDEX "idx_stable_unit_id" ON "track_mappings" ("stable_unit_id");
CREATE UNIQUE INDEX "idx_detector_device" ON "track_mappings" ("detector_id", "device_id");
CREATE INDEX "idx_track_mappings_deleted_at" ON "track_mappings" ("deleted_at");
