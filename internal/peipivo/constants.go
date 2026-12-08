package peipivo

const (
	SOURCE                   = "peipivo-mcp"
	UNKNOWN_CATEGORY         = "unknown"
	UNKNOWN_DIRECTION        = "unknown"
	BOT_RECORD_NOTE          = "This is the Peipivo account purchase record, not the VPN panel status. Verify the actual panel state via the separate Remnawave MCP."
	BILLING_META_NOTE        = "deposit = a balance credit (money added to the balance), not a purchase. Only a completed subscription_payment confirms a purchase. bot_record_status is the bot-side purchase record, not the VPN panel status; verify the actual panel state via the separate Remnawave MCP."
	REFERRAL_META_NOTE       = "Aggregates belong to the account owner only; invited users' personal data is intentionally excluded. The referrer earns reward_per_first_paid_period once, after an invited user pays for the first subscription period."
	SUBSCRIPTION_META_NOTE   = "Peipivo subscription records are not the VPN panel status."
	TICKETS_META_NOTE        = "Tickets belong to the account owner only; messages and media are intentionally excluded."
	PAYMENT_STATUS_META_NOTE = "This does not expose payment-provider attempt status. not_completed is not proof of pending or failure."
	GIFTS_META_NOTE          = "Gifts bought by this account only. paid: the link was not opened yet; pending_activation: the recipient opened the link but has not confirmed; delivered: the gift was activated. Gift links and recipients are intentionally excluded."
)
