-- Additive upgrade. Existing user IDs, credentials, sessions and audit history survive.
ALTER TABLE mail_outbox ALTER COLUMN user_id DROP NOT NULL;
ALTER TABLE mail_outbox ADD COLUMN recipient_email text CHECK(recipient_email IS NULL OR recipient_email=lower(recipient_email));
CREATE TABLE staff_requests (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), requested_by uuid,
 name text NOT NULL CHECK(length(name) BETWEEN 2 AND 80), email text NOT NULL CHECK(email=lower(email)),
 role text NOT NULL CHECK(role IN('admin','moderator','verification_officer','super_admin')),
 scope jsonb NOT NULL DEFAULT '{}', reason text NOT NULL,
 status text NOT NULL DEFAULT 'PENDING_SUPER_ADMIN_REVIEW' CHECK(status IN('PENDING_SUPER_ADMIN_REVIEW','NEEDS_INFORMATION','REJECTED','INVITED','ACCEPTED','ACTIVE','REVOKED','EXPIRED')),
 token_hash text UNIQUE, target_user uuid REFERENCES users(id) ON DELETE SET NULL, review_round integer NOT NULL DEFAULT 1,
 base_role text, policy_accepted_at timestamptz, expires_at timestamptz NOT NULL DEFAULT now()+interval '7 days',
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX staff_one_pending ON staff_requests(email) WHERE status IN('PENDING_SUPER_ADMIN_REVIEW','NEEDS_INFORMATION','INVITED','ACCEPTED');
CREATE INDEX staff_review_queue ON staff_requests(status,created_at DESC,id);
CREATE TABLE staff_request_decisions (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), request_id uuid NOT NULL REFERENCES staff_requests(id),
 reviewer uuid, decision text NOT NULL CHECK(decision IN('APPROVED','REJECTED','NEEDS_INFORMATION','REVOKED')),
 reason text NOT NULL, review_round integer NOT NULL DEFAULT 1, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX staff_approval_once ON staff_request_decisions(request_id,reviewer,review_round) WHERE decision='APPROVED';
CREATE TRIGGER staff_decisions_append_only BEFORE UPDATE OR DELETE ON staff_request_decisions FOR EACH ROW EXECUTE FUNCTION deny_audit_mutation();
-- A physical three-row key space enforces capacity even under concurrent SQL writes.
CREATE TABLE super_admin_seats (
 seat smallint PRIMARY KEY CHECK(seat BETWEEN 1 AND 3), user_id uuid UNIQUE REFERENCES users(id),
 request_id uuid UNIQUE REFERENCES staff_requests(id), CHECK(num_nonnulls(user_id,request_id)=1)
);
INSERT INTO super_admin_seats(seat,user_id) SELECT row_number() OVER(ORDER BY created_at,id),id FROM users WHERE role='super_admin' AND NOT suspended;
CREATE FUNCTION protect_super_admin() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE was_active boolean:=false; is_active boolean:=false;
BEGIN
 PERFORM pg_advisory_xact_lock(17290345);
 IF TG_OP<>'INSERT' THEN was_active:=OLD.role='super_admin' AND NOT OLD.suspended; END IF;
 IF TG_OP<>'DELETE' THEN is_active:=NEW.role='super_admin' AND NOT NEW.suspended; END IF;
 IF was_active AND NOT is_active THEN
  IF NOT EXISTS(SELECT 1 FROM users WHERE role='super_admin' AND NOT suspended AND id<>OLD.id) THEN
   RAISE EXCEPTION 'The last recoverable super administrator must be preserved' USING ERRCODE='23514';
  END IF;
  DELETE FROM super_admin_seats WHERE user_id=OLD.id;
 END IF;
 IF is_active AND NOT was_active AND NOT EXISTS(SELECT 1 FROM super_admin_seats WHERE user_id=NEW.id) THEN
  INSERT INTO super_admin_seats(seat,user_id) SELECT n,NEW.id FROM generate_series(1,3) n WHERE NOT EXISTS(SELECT 1 FROM super_admin_seats WHERE seat=n) ORDER BY n LIMIT 1 ON CONFLICT DO NOTHING;
  IF NOT EXISTS(SELECT 1 FROM super_admin_seats WHERE user_id=NEW.id) THEN
   RAISE EXCEPTION 'All three super-administrator seats are allocated' USING ERRCODE='23514';
  END IF;
 END IF;
 IF TG_OP='UPDATE' AND (OLD.role<>NEW.role OR OLD.suspended<>NEW.suspended) THEN
  DELETE FROM sessions WHERE user_id=NEW.id;
 END IF;
 IF TG_OP='DELETE' THEN RETURN OLD; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER protect_super_admin AFTER INSERT OR UPDATE OF role,suspended ON users FOR EACH ROW EXECUTE FUNCTION protect_super_admin();
CREATE TRIGGER protect_super_admin_delete BEFORE DELETE ON users FOR EACH ROW EXECUTE FUNCTION protect_super_admin();
CREATE FUNCTION check_super_admin_seats() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF EXISTS(SELECT 1 FROM users u WHERE u.role='super_admin' AND NOT u.suspended AND NOT EXISTS(SELECT 1 FROM super_admin_seats s WHERE s.user_id=u.id))
 OR EXISTS(SELECT 1 FROM super_admin_seats s JOIN users u ON u.id=s.user_id WHERE u.role<>'super_admin' OR u.suspended) THEN
  RAISE EXCEPTION 'Every active super administrator requires exactly one seat' USING ERRCODE='23514';
 END IF;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER check_super_admin_seats AFTER INSERT OR UPDATE OR DELETE ON super_admin_seats DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION check_super_admin_seats();
CREATE TABLE staff_scopes(user_id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE, scope jsonb NOT NULL, request_id uuid NOT NULL REFERENCES staff_requests(id));
CREATE TABLE complaint_categories(id text PRIMARY KEY,name text NOT NULL CHECK(length(name) BETWEEN 2 AND 100),active boolean NOT NULL DEFAULT true);
INSERT INTO complaint_categories VALUES
 ('healthcare','Healthcare service problems',true),('information','Incorrect service information',true),('water-sanitation','Water and sanitation',true),
 ('infrastructure','Community infrastructure',true),('accessibility','Accessibility barriers',true),('education','Education services',true),
 ('organization','Registered organizations',true),('community','Community assistance',true),('technical','ReachAid technical problems',true),('other','Other concerns',true);
CREATE TABLE complaints (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), reference text NOT NULL UNIQUE DEFAULT ('RA-'||upper(substr(replace(gen_random_uuid()::text,'-',''),1,16))),
 user_id uuid REFERENCES users(id) ON DELETE SET NULL, category text NOT NULL REFERENCES complaint_categories(id),
 title text NOT NULL CHECK(length(title) BETWEEN 5 AND 160), description text NOT NULL CHECK(length(description) BETWEEN 20 AND 8000),
 location text NOT NULL DEFAULT '' CHECK(length(location)<=200), service_id uuid REFERENCES services(id),
 status text NOT NULL DEFAULT 'SUBMITTED' CHECK(status IN('SUBMITTED','PENDING_REVIEW','UNDER_REVIEW','ASSIGNED','IN_PROGRESS','AWAITING_USER','RESOLVED','CLOSED','REJECTED','ESCALATED')),
 priority text NOT NULL DEFAULT 'normal' CHECK(priority IN('normal','high','urgent')), assigned_to uuid REFERENCES users(id) ON DELETE SET NULL,
 idempotency_key uuid NOT NULL, input_digest text NOT NULL, version integer NOT NULL DEFAULT 1,
 created_at timestamptz NOT NULL DEFAULT now(),updated_at timestamptz NOT NULL DEFAULT now(),due_at timestamptz NOT NULL DEFAULT now()+interval '7 days',
 UNIQUE(user_id,idempotency_key)
);
CREATE INDEX complaints_personal ON complaints(user_id,created_at DESC,id);
CREATE INDEX complaints_queue ON complaints(assigned_to,status,created_at DESC,id);
CREATE INDEX complaints_oversight ON complaints(status,category,created_at DESC,id);
CREATE TABLE complaint_messages(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),complaint_id uuid NOT NULL REFERENCES complaints(id),author uuid REFERENCES users(id) ON DELETE SET NULL,internal boolean NOT NULL DEFAULT false,body text NOT NULL CHECK(length(body) BETWEEN 2 AND 4000),created_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX complaint_messages_case ON complaint_messages(complaint_id,created_at,id);
CREATE TABLE complaint_history(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),complaint_id uuid NOT NULL REFERENCES complaints(id),actor uuid,action text NOT NULL,previous_status text NOT NULL DEFAULT '',status text NOT NULL,reason text NOT NULL,created_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX complaint_history_case ON complaint_history(complaint_id,created_at,id);
CREATE TRIGGER complaint_history_append_only BEFORE UPDATE OR DELETE ON complaint_history FOR EACH ROW EXECUTE FUNCTION deny_audit_mutation();
CREATE TABLE notifications(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,kind text NOT NULL,href text NOT NULL,read_at timestamptz,created_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX notification_inbox ON notifications(user_id,created_at DESC,id);
