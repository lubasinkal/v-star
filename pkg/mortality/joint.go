package mortality

import (
	"errors"
	"math"
)

// JointLife models two lives (x) and (y), assumed independent.
//
//	_t p_xy       = _t p_x · _t p_y                  (both alive)
//	_t p_{x̄ȳ}    = _t p_x + _t p_y − _t p_xy        (at least one alive)
type JointLife struct {
	X, Y       MortalityTable
	AgeX, AgeY int
	v          float64 // discount factor 1/(1+i)
}

// NewJointLife creates a joint-life model at annual interest rate i.
func NewJointLife(x, y MortalityTable, ageX, ageY int, i float64) (*JointLife, error) {
	if x == nil || y == nil {
		return nil, errors.New("mortality: nil table")
	}
	if ageX < 0 || ageY < 0 || math.IsNaN(i) || math.IsInf(i, 0) || i <= -1 {
		return nil, errors.New("mortality: invalid age or interest rate")
	}
	return &JointLife{X: x, Y: y, AgeX: ageX, AgeY: ageY, v: 1 / (1 + i)}, nil
}

// JointSurvival returns _t p_xy, the probability both lives survive t years.
func (j *JointLife) JointSurvival(t int) float64 {
	return j.X.Px(j.AgeX, t) * j.Y.Px(j.AgeY, t)
}

// LastSurvivor returns the probability at least one life survives t years.
func (j *JointLife) LastSurvivor(t int) float64 {
	px := j.X.Px(j.AgeX, t)
	py := j.Y.Px(j.AgeY, t)
	return px + py - px*py
}

// JointAnnuityDue returns ä_xy = Σ v^t · _t p_xy, paid while both are alive.
func (j *JointLife) JointAnnuityDue() float64 {
	return j.annuity(j.JointSurvival)
}

// LastSurvivorAnnuityDue returns ä_{x̄ȳ} = ä_x + ä_y − ä_xy.
func (j *JointLife) LastSurvivorAnnuityDue() float64 {
	return j.annuity(j.LastSurvivor)
}

// ReversionaryAnnuityDue returns the annuity paid to (y) after (x) dies,
// ä_{y|x} = ä_y − ä_xy.
func (j *JointLife) ReversionaryAnnuityDue() float64 {
	ay := j.annuity(func(t int) float64 { return j.Y.Px(j.AgeY, t) })
	return ay - j.JointAnnuityDue()
}

// annuity sums v^t · surv(t) until survival reaches zero.
func (j *JointLife) annuity(surv func(t int) float64) float64 {
	total := 0.0
	disc := 1.0
	limit := max(j.X.MaxAge(), j.Y.MaxAge()) + 1
	for t := 0; t <= limit; t++ {
		total += disc * surv(t)
		disc *= j.v
	}
	return total
}
