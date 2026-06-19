package http

import (
	"context"
	"fmt"
)

func (a *API) clearEventDetails(ctx context.Context, eventID int64) {
	tables := []string{
		"event_claim_details", "event_hearing_details", "event_decision_details",
		"event_payment_details", "event_appeal_details", "event_writ_details", "event_response_details",
	}
	for _, t := range tables {
		_, _ = a.DB.Pool.Exec(ctx, fmt.Sprintf(`DELETE FROM %s WHERE event_id = $1`, t), eventID)
	}
}

func (a *API) insertEventDetails(ctx context.Context, eventID int64, typ string, body map[string]any) error {
	switch typ {
	case "claim_filed":
		court := str(body["court_name"])
		if court == "" {
			return nil
		}
		_, err := a.DB.Pool.Exec(ctx, `
			INSERT INTO event_claim_details (event_id, court_name) VALUES ($1, $2)
			ON CONFLICT (event_id) DO UPDATE SET court_name = EXCLUDED.court_name
		`, eventID, court)
		return err
	case "hearing_scheduled":
		hd := str(body["hearing_date"])
		if hd == "" {
			return nil
		}
		hf := str(body["hearing_format"])
		if hf == "" {
			hf = "offline"
		}
		_, err := a.DB.Pool.Exec(ctx, `
			INSERT INTO event_hearing_details (event_id, hearing_date, hearing_format_code)
			VALUES ($1, $2::timestamp, $3)
			ON CONFLICT (event_id) DO UPDATE SET
			  hearing_date = EXCLUDED.hearing_date,
			  hearing_format_code = EXCLUDED.hearing_format_code
		`, eventID, hd, hf)
		return err
	case "decision_made":
		dr := str(body["decision_result"])
		if dr == "" {
			return nil
		}
		_, err := a.DB.Pool.Exec(ctx, `
			INSERT INTO event_decision_details (event_id, decision_result_code)
			VALUES ($1, $2)
			ON CONFLICT (event_id) DO UPDATE SET decision_result_code = EXCLUDED.decision_result_code
		`, eventID, dr)
		return err
	case "payment":
		amt := str(body["payment_amount"])
		if amt == "" {
			return nil
		}
		_, err := a.DB.Pool.Exec(ctx, `
			INSERT INTO event_payment_details (event_id, payment_amount, payment_purpose)
			VALUES ($1, $2::numeric, NULLIF($3,''))
			ON CONFLICT (event_id) DO UPDATE SET
			  payment_amount = EXCLUDED.payment_amount,
			  payment_purpose = EXCLUDED.payment_purpose
		`, eventID, amt, str(body["payment_purpose"]))
		return err
	case "appeal_filed":
		inst := str(body["instance"])
		if inst == "" {
			return nil
		}
		_, err := a.DB.Pool.Exec(ctx, `
			INSERT INTO event_appeal_details (event_id, instance) VALUES ($1, $2)
			ON CONFLICT (event_id) DO UPDATE SET instance = EXCLUDED.instance
		`, eventID, inst)
		return err
	case "writ_received":
		wn := str(body["writ_number"])
		if wn == "" {
			return nil
		}
		_, err := a.DB.Pool.Exec(ctx, `
			INSERT INTO event_writ_details (event_id, writ_number) VALUES ($1, $2)
			ON CONFLICT (event_id) DO UPDATE SET writ_number = EXCLUDED.writ_number
		`, eventID, wn)
		return err
	case "response_received":
		fw := str(body["from_whom"])
		if fw == "" {
			return nil
		}
		_, err := a.DB.Pool.Exec(ctx, `
			INSERT INTO event_response_details (event_id, from_whom) VALUES ($1, $2)
			ON CONFLICT (event_id) DO UPDATE SET from_whom = EXCLUDED.from_whom
		`, eventID, fw)
		return err
	default:
		return nil
	}
}
