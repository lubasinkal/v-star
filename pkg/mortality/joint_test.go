package mortality

import (
	"math"
	"testing"
)

func TestJointLife(t *testing.T) {
	tbl, _ := TableFromLaw("dm", DeMoivre{Omega: 100}, 100)
	j, err := NewJointLife(tbl, tbl, 60, 70, 0.03)
	if err != nil {
		t.Fatal(err)
	}
	// de Moivre: _10p_60 = 30/40, _10p_70 = 20/30.
	px, py := 30.0/40, 20.0/30
	if got := j.JointSurvival(10); math.Abs(got-px*py) > 1e-9 {
		t.Errorf("joint %v want %v", got, px*py)
	}
	if got := j.LastSurvivor(10); math.Abs(got-(px+py-px*py)) > 1e-9 {
		t.Errorf("last %v", got)
	}
	// ä_{x̄ȳ} = ä_x + ä_y − ä_xy, so reversionary = last − ä_x.
	cx, _ := NewCommutation(tbl, 0.03)
	ax, ay := cx.WholeLifeAnnuityDue(60), cx.WholeLifeAnnuityDue(70)
	if got := j.JointAnnuityDue(); math.Abs(got-(ax+ay-j.LastSurvivorAnnuityDue())) > 1e-9 {
		t.Errorf("identity broken: %v", got)
	}
	if got := j.ReversionaryAnnuityDue(); math.Abs(got-(j.LastSurvivorAnnuityDue()-ax)) > 1e-9 {
		t.Errorf("reversionary %v", got)
	}
	if _, err := NewJointLife(nil, tbl, 1, 1, 0.03); err == nil {
		t.Error("nil table")
	}
}

func TestSelectTable(t *testing.T) {
	ult, _ := TableFromLaw("dm", DeMoivre{Omega: 100}, 100)
	sel := make([][]float64, 100)
	for x := range sel {
		sel[x] = []float64{0.5 * ult.Qx(x), 0.8 * ult.Qx(x+1)}
	}
	s, err := NewSelectTable(2, sel, ult)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Qx(50, 0); math.Abs(got-0.5*ult.Qx(50)) > 1e-12 {
		t.Errorf("select rate %v", got)
	}
	if got := s.Qx(50, 2); got != ult.Qx(52) {
		t.Errorf("ultimate rate %v", got)
	}
	want := (1 - s.Qx(50, 0)) * (1 - s.Qx(50, 1)) * (1 - ult.Qx(52))
	if got := s.Px(50, 0, 3); math.Abs(got-want) > 1e-12 {
		t.Errorf("px %v want %v", got, want)
	}
	if _, err := NewSelectTable(2, [][]float64{{1}}, ult); err == nil {
		t.Error("bad row length")
	}
}
