CREATE TABLE audit_events (
    id            BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    request_id    UUID        NOT NULL,
    session_id    UUID,
    action        TEXT        NOT NULL,
    resource_type TEXT        NOT NULL,
    resource_id   UUID,
    result        TEXT        NOT NULL,
    error_code    TEXT,
    duration_ms   BIGINT      NOT NULL,
    metadata      JSONB       NOT NULL,

    CONSTRAINT audit_events_result_known CHECK (result IN ('success', 'rejected', 'error'))
);

CREATE INDEX audit_events_resource_id_idx ON audit_events (resource_id, id DESC);
CREATE INDEX audit_events_request_id_idx ON audit_events (request_id);

CREATE FUNCTION reject_row_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION '% is append-only', TG_TABLE_NAME;
END;
$$;

CREATE TRIGGER audit_events_append_only
    BEFORE UPDATE OR DELETE ON audit_events
    FOR EACH ROW EXECUTE FUNCTION reject_row_change();

CREATE TRIGGER movements_append_only
    BEFORE UPDATE OR DELETE ON movements
    FOR EACH ROW EXECUTE FUNCTION reject_row_change();
