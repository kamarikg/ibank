package stats

func FileByCategory(payments []types.Payment, category types.Category) []types.Payment {
	var filtered [] types.Payment
	for _, payment := range payment {
		if payment.Category == category {
			filtered = append(filtered, payment)
		}
	}
	return filtered

}