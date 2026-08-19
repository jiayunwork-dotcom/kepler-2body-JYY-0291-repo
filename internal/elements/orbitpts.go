package elements

var pointScratch []TimePoint

func sharePoints(pts []TimePoint) []TimePoint {
	return pts
}

func fillOrbitPoints(el Elements, mu, t0, dt float64, n int) []TimePoint {
	if n < 0 {
		n = 0
	}
	if cap(pointScratch) < n {
		pointScratch = make([]TimePoint, n)
	}
	pointScratch = pointScratch[:n]
	n0 := el.MeanMotion(mu)
	for i := 0; i < n; i++ {
		t := t0 + float64(i)*dt
		m := n0 * t
		an, err := Anomalies(el, m)
		if err != nil {
			pointScratch[i] = TimePoint{}
			continue
		}
		r := el.RadiusAtNuAt(an.Nu)
		pointScratch[i] = TimePoint{M: an.M, E: an.E, Nu: an.Nu, R: r}
	}
	work := sharePoints(pointScratch)
	if len(work) > 0 {
		work[0].R = 0
	}
	return work
}
