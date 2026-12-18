package main
import ("errors"; "math")
func num(d map[string]any, k string, def float64) float64 { if v,ok:=d[k].(float64); ok { return v }; return def }
func round(v float64) float64 { return math.Round(v) }
func round2(v float64) float64 { return math.Round(v*100)/100 }
var demoInput = map[string]any{ "a_pm": 543.0, "b_pm": 543.0, "c_pm": 543.0, "alpha_deg": 90.0, "beta_deg": 90.0, "gamma_deg": 90.0, "h": 1.0, "k": 1.0, "l": 1.0, "wavelength_pm": 154.0 }

func compute(d map[string]any) (map[string]any, error) {
 a, b, c := num(d, "a_pm", 543), num(d, "b_pm", 543), num(d, "c_pm", 543)
 al, be, ga := num(d, "alpha_deg", 90), num(d, "beta_deg", 90), num(d, "gamma_deg", 90)
 h, k, l := num(d, "h", 1), num(d, "k", 1), num(d, "l", 1)
 lam := num(d, "wavelength_pm", 154)
 if a <= 0 || b <= 0 || c <= 0 || lam <= 0 || (h == 0 && k == 0 && l == 0) { return nil, errors.New("invalid lattice") }
 eq := func(x, y float64) bool { return math.Abs(x-y) < 0.5 }
 sys := "triclinic"
 switch {
 case eq(a,b) && eq(b,c) && eq(al,90) && eq(be,90) && eq(ga,90): sys = "cubic"
 case eq(a,b) && eq(al,90) && eq(be,90) && eq(ga,90): sys = "tetragonal"
 case eq(al,90) && eq(be,90) && eq(ga,90): sys = "orthorhombic"
 case eq(a,b) && eq(al,90) && eq(be,90) && eq(ga,120): sys = "hexagonal"
 case eq(a,b) && eq(b,c) && eq(al,be) && eq(be,ga): sys = "rhombohedral"
 case eq(al,90) && eq(ga,90): sys = "monoclinic"
 }
 dSpacing := a / math.Sqrt(h*h+k*k+l*l)
 s := lam / (2 * dSpacing)
 bragg := 0.0
 if s <= 1 { bragg = 2 * math.Asin(s) * 180 / math.Pi }
 return map[string]any{"crystal_system": sys, "a_pm": a, "b_pm": b, "c_pm": c,
  "cell_volume_pm3": round(a*b*c), "d_spacing_pm": round2(dSpacing),
  "bragg_two_theta_deg": round2(bragg), "reflection": []float64{h, k, l},
  "note": "d-spacing via cubic formula"}, nil
}

