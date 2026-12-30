package approvals

// RefusalRules are the rules that end a request the owner signed, but for the pre-trade rules an
// order is checked against: those that kept a fief's change or an order from being taken. The UI
// has words for each. A test of cmd/core compares them with what the contexts refuse by.
func RefusalRules() []string {
	return []string{
		"account", "account_cash", "account_connection", "agent_eval", "agent_installed", "agent_replaced",
		"changed_since", "drawdown_limit", "exit_reserve", "fee_rule", "fee_rule_currency", "fief_state", "fief_value", "kept_fill",
		"kill", "lease_ceiling", "lease_usage", "manual_mode", "open_orders", "order_expired", "order_state",
		"rule_set", "rule_set_expired", "sleeve_cash", "thesis_version", "too_many_rules",
		"too_much_by_hand",
	}
}
