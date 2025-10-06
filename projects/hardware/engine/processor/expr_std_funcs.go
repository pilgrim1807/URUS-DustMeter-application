package processor

import "math"

var exprStdFuncs = ExprEnv{
	// consts
	"PI": math.Pi,
	"E":  math.E,

	// type conversions
	"f64toi64": func(x float64) int64 {
		return int64(x)
	},
	"i64tof64": func(x int64) float64 {
		return float64(x)
	},

	// common
	"copysign": math.Copysign,

	// logs
	"log":   math.Log,
	"log10": math.Log10,

	// comparisons
	"min": math.Min,
	"max": math.Max,

	// trig
	"sin":   math.Sin,
	"cos":   math.Cos,
	"tan":   math.Tan,
	"asin":  math.Asin,
	"acos":  math.Acos,
	"atan":  math.Atan,
	"atan2": math.Atan2,
}
