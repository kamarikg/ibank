package stats

import "github.com/kamarikg/ibank/pkg/bank/types"


func FileByCategory(payments []types.Payment, category types.Category) []types.Payment {
	var filtered [] types.Payment
	for _, payment := range payment {
		if payment.Category == category {
			filtered = append(filtered, payment)
		}
	}
	return filtered

}