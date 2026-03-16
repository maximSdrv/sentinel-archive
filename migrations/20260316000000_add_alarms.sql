-- Create "alarms" table
CREATE TABLE "alarms" (
  "id" text NOT NULL,
  "source_id" text NOT NULL,
  "class_name" text NOT NULL,
  "detected_at" timestamptz NOT NULL,
  "last_updated" timestamptz NOT NULL,
  "detect_count" bigint NOT NULL DEFAULT 1,
  "frequencies" float8[] NOT NULL DEFAULT '{}',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id")
);
-- Create index "alarms_source_id_idx" to table: "alarms"
CREATE INDEX "alarms_source_id_idx" ON "alarms" ("source_id");
-- Create index "alarms_detected_at_idx" to table: "alarms"
CREATE INDEX "alarms_detected_at_idx" ON "alarms" ("detected_at");
