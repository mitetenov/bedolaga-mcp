package peipivo

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
)

// These golden cases were captured by running the committed Python unit suite
// before replacing that implementation. They exercise its real normalization,
// privacy, ownership, chronology and money contracts without a Python runtime.
//
//go:embed golden.json
var goldens []byte

func decodeJSON(b []byte) any {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v any
	if e := d.Decode(&v); e != nil {
		panic(e)
	}
	return v
}
func normalized(v any) any {
	b, e := json.Marshal(v)
	if e != nil {
		panic(e)
	}
	var out any
	json.Unmarshal(b, &out)
	return out
}
func TestCommittedContractGolden(t *testing.T) {
	for i, v := range arr(decodeJSON(goldens)) {
		m := obj(v)
		name := m["name"].(string)
		args := arr(m["args"])
		kwargs := obj(m["kwargs"])
		t.Run(fmt.Sprintf("%03d_%s", i, name), func(t *testing.T) {
			arg := func(i int) any {
				if i < len(args) {
					return args[i]
				}
				return nil
			}
			limit := func(i int, def int) int {
				v := arg(i)
				if v == nil {
					v = kwargs["limit"]
				}
				n, ok := integer(v)
				if !ok {
					return def
				}
				return int(n)
			}
			owner := func(i int) any {
				v := arg(i)
				if v == nil {
					v = kwargs["owner_id"]
				}
				return v
			}
			var got any
			switch name {
			case "sanitize_user":
				got = userData(obj(arg(0)))
			case "sanitize_billing":
				got = billingData(obj(arg(0)), arg(1), limit(2, 20))
			case "sanitize_subscriptions":
				got = subscriptionData(obj(arg(0)), arg(1), owner(2))
			case "sanitize_tickets":
				got = ticketsData(arg(0), owner(1))
			case "sanitize_payment_status":
				got = paymentData(arg(0), owner(1), limit(2, 5))
			case "accounting_status":
				got = accounting(arg(0))
			case "bot_subscription_record":
				got = botRecord(arg(0))
			case "bot_subscription_records":
				got = botRecords(obj(arg(0)))
			case "latest_completed_deposit":
				got = summary(arr(arg(0)), "deposit")
			case "latest_completed_subscription_purchase":
				got = summary(arr(arg(0)), "subscription_payment")
			case "purchased_after_latest_deposit":
				got = purchased(arr(arg(0)))
			case "money_pair", "amount_money", "balance_money", "total_earned_money", "month_earned_money":
				k, r := money(arg(0), name == "amount_money")
				if k == nil {
					got = nil
					break
				}
				if name == "money_pair" {
					got = M{"kopeks": k, "rubles": r}
					break
				}
				prefix := map[string]string{"amount_money": "amount", "balance_money": "balance", "total_earned_money": "total_earned", "month_earned_money": "month_earned"}[name]
				got = M{prefix + "_kopeks": k, prefix + "_rubles": r}
			default:
				t.Fatalf("unhandled golden function %s", name)
			}
			if !reflect.DeepEqual(normalized(got), normalized(m["expected"])) {
				a, _ := json.Marshal(got)
				b, _ := json.Marshal(m["expected"])
				t.Fatalf("got %s\nwant %s", a, b)
			}
		})
	}
}

func TestReferralData(t *testing.T) {
	detail := M{"referral_code": "REF1", "invited_count": json.Number("3"), "paid_referrals": json.Number("1"),
		"total_earned_kopeks": json.Number("15900"), "month_earned_kopeks": json.Number("0"),
		"reward_per_first_paid_period_kopeks": json.Number("15900")}
	user := M{"id": json.Number("42"), "referred_by_id": nil}
	rewards := M{"items": []any{
		M{"id": json.Number("1"), "user_id": json.Number("42"), "type": "referral_reward", "amount_kopeks": json.Number("15900"), "is_completed": true, "created_at": "2026-12-01T10:00:00Z"},
		M{"id": json.Number("2"), "user_id": json.Number("7"), "type": "referral_reward", "amount_kopeks": json.Number("15900"), "is_completed": true},
		M{"id": json.Number("3"), "user_id": json.Number("42"), "type": "deposit", "amount_kopeks": json.Number("100"), "is_completed": true},
	}}
	got := normalized(referralData(detail, user, rewards)).(map[string]any)
	if got["referral_code"] != "REF1" || got["invited_count"] != 3.0 || got["paid_referrals"] != 1.0 || got["was_referred"] != false ||
		got["total_earned_rubles"] != 159.0 || got["month_earned_kopeks"] != 0.0 || got["reward_per_first_paid_period_rubles"] != 159.0 {
		t.Fatalf("unexpected referrals: %v", got)
	}
	if recent := got["recent_referral_rewards"].([]any); len(recent) != 1 || recent[0].(map[string]any)["id"] != 1.0 {
		t.Fatalf("unexpected rewards: %v", recent)
	}
}

func TestGiftsData(t *testing.T) {
	raw := M{"items": []any{
		M{"id": json.Number("5"), "tariff_name": "Стандарт", "period_days": json.Number("30"), "price_kopeks": json.Number("29900"), "status": "pending_activation", "paid_at": "2026-12-01T10:00:00Z", "code": "secret-link", "delivered_at": nil},
		M{"id": json.Number("4"), "tariff_name": "Стандарт", "period_days": json.Number("90"), "price_kopeks": json.Number("79900"), "status": "refunded"},
		"invalid",
	}}
	got := normalized(giftsData(raw, 20)).(map[string]any)
	gifts := got["gift_purchases"].([]any)
	if len(gifts) != 2 || got["scope"] != "own_gift_purchases" || got["meta"] != GIFTS_META_NOTE {
		t.Fatalf("unexpected gifts: %v", got)
	}
	first, second := gifts[0].(map[string]any), gifts[1].(map[string]any)
	if first["activation_status"] != "pending_activation" || first["price_rubles"] != 299.0 || first["period_days"] != 30.0 || second["activation_status"] != "unknown" {
		t.Fatalf("unexpected gift fields: %v", gifts)
	}
	if fmt.Sprint(got) != fmt.Sprint(normalized(got)) || bytes.Contains([]byte(fmt.Sprint(got)), []byte("secret-link")) {
		t.Fatal("gift link leaked")
	}
	if len(arr(giftsData(raw, 1)["gift_purchases"])) != 1 {
		t.Fatal("limit ignored")
	}
}
