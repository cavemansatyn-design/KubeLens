package checks

import "github.com/kubelens/kubelens/internal/model"

func Pass(c Check, msg string) model.CheckResult {
	return model.CheckResult{ID: c.ID(), Category: c.Category(), Name: c.Name(), Status: model.StatusPass, Message: msg}
}

func PassWithObserved(c Check, msg string, observed map[string]any) model.CheckResult {
	return model.CheckResult{ID: c.ID(), Category: c.Category(), Name: c.Name(), Status: model.StatusPass, Message: msg, Observed: observed}
}

func Warn(c Check, msg, rec string, observed map[string]any) model.CheckResult {
	return model.CheckResult{ID: c.ID(), Category: c.Category(), Name: c.Name(), Status: model.StatusWarn, Message: msg, Recommendation: rec, Observed: observed}
}

func Fail(c Check, msg, rec string, observed map[string]any) model.CheckResult {
	return model.CheckResult{ID: c.ID(), Category: c.Category(), Name: c.Name(), Status: model.StatusFail, Message: msg, Recommendation: rec, Observed: observed}
}

func Skip(c Check, msg string) model.CheckResult {
	return model.CheckResult{ID: c.ID(), Category: c.Category(), Name: c.Name(), Status: model.StatusSkip, Message: msg}
}
