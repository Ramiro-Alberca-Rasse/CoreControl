package main

import (
	"image/color"
	"math"
)

// smooth interpola la serie con una curva Catmull-Rom.
func smooth(d []float64, pos float64) float64 {
	n := len(d)
	i := max(0, min(int(pos), n-2))
	t := pos - float64(i)
	a, b, c, e := d[max(0, i-1)], d[i], d[i+1], d[min(n-1, i+2)]
	return b + 0.5*t*(c-a+t*(2*a-5*b+4*c-e+t*(3*(b-c)+e-a)))
}

// areaPixel devuelve la línea (con borde suavizado) o el degradado bajo ella.
// step es cuántas muestras avanza cada píxel; at convierte °C en altura.
func areaPixel(d []float64, pos, step, y, bottom float64, at func(float64) float64, c color.NRGBA) color.NRGBA {
	if len(d) < 2 || pos < 0 || step <= 0 {
		return color.NRGBA{}
	}
	line := at(smooth(d, pos))
	slope := at(smooth(d, math.Min(pos+step, float64(len(d)-1)))) - line
	dist := math.Abs(y-line) / math.Sqrt(1+slope*slope)
	alpha := math.Max(0, math.Min(1, 2-dist)) * 255
	if y > line && bottom > line {
		alpha = math.Max(alpha, 110*math.Max(0, (bottom-y)/(bottom-line)))
	}
	c.A = uint8(alpha)
	return c
}

// over superpone un color semitransparente sobre otro.
func over(top, under color.NRGBA) color.NRGBA {
	a, b := float64(top.A)/255, float64(under.A)/255
	out := a + b*(1-a)
	if out == 0 {
		return color.NRGBA{}
	}
	mix := func(x, y uint8) uint8 { return uint8((float64(x)*a + float64(y)*b*(1-a)) / out) }
	return color.NRGBA{mix(top.R, under.R), mix(top.G, under.G), mix(top.B, under.B), uint8(out * 255)}
}
