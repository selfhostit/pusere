// Package geo holds Pusere's geometry: distances, simplifying a track for drawing,
// and finding where someone stayed. Pure functions, no database.
package geo

import (
	"math"
	"time"
)

// Point is one location at one time.
type Point struct {
	Lat, Lon float64
	At       time.Time
}

const earthRadius = 6371000.0 // meters

// Distance is the great-circle distance between two points in meters.
func Distance(a, b Point) float64 {
	rad := math.Pi / 180
	dLat := (b.Lat - a.Lat) * rad
	dLon := (b.Lon - a.Lon) * rad
	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(a.Lat*rad)*math.Cos(b.Lat*rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * earthRadius * math.Asin(math.Sqrt(h))
}

// Length is the length of a track in meters.
func Length(track []Point) float64 {
	total := 0.0
	for i := 1; i < len(track); i++ {
		total += Distance(track[i-1], track[i])
	}
	return total
}

// Simplify drops points that lie within tolerance meters of the line through their
// neighbours (Douglas-Peucker), keeping the first and last point. The points kept
// keep their times.
func Simplify(track []Point, tolerance float64) []Point {
	if len(track) < 3 {
		return track
	}
	keep := make([]bool, len(track))
	keep[0], keep[len(track)-1] = true, true
	type span struct{ from, to int }
	stack := []span{{0, len(track) - 1}}
	for len(stack) > 0 {
		s := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		far, farthest := 0.0, -1
		for i := s.from + 1; i < s.to; i++ {
			if d := offLine(track[i], track[s.from], track[s.to]); d > far {
				far, farthest = d, i
			}
		}
		if farthest >= 0 && far > tolerance {
			keep[farthest] = true
			stack = append(stack, span{s.from, farthest}, span{farthest, s.to})
		}
	}
	out := make([]Point, 0, len(track))
	for i, p := range track {
		if keep[i] {
			out = append(out, p)
		}
	}
	return out
}

// offLine is how far p is from the segment a-b, in meters, on a flat projection
// around a (exact enough for the short segments of one day).
func offLine(p, a, b Point) float64 {
	rad := math.Pi / 180
	scale := math.Cos(a.Lat * rad)
	x := func(q Point) float64 { return (q.Lon - a.Lon) * rad * scale * earthRadius }
	y := func(q Point) float64 { return (q.Lat - a.Lat) * rad * earthRadius }
	px, py, bx, by := x(p), y(p), x(b), y(b)
	length2 := bx*bx + by*by
	if length2 == 0 {
		return math.Hypot(px, py)
	}
	t := math.Max(0, math.Min(1, (px*bx+py*by)/length2))
	return math.Hypot(px-t*bx, py-t*by)
}

// Stay is a place someone stayed at for a while.
type Stay struct {
	Lat, Lon float64
	From, To time.Time
}

// Stays finds where someone stayed within radius meters for at least minimum, in a
// track sorted by time.
func Stays(track []Point, radius float64, minimum time.Duration) []Stay {
	var stays []Stay
	for i := 0; i < len(track); {
		j := i + 1
		for j < len(track) && Distance(track[i], track[j]) <= radius {
			j++
		}
		if track[j-1].At.Sub(track[i].At) >= minimum {
			lat, lon := 0.0, 0.0
			for _, p := range track[i:j] {
				lat += p.Lat
				lon += p.Lon
			}
			n := float64(j - i)
			stays = append(stays, Stay{Lat: lat / n, Lon: lon / n, From: track[i].At, To: track[j-1].At})
			i = j
		} else {
			i++
		}
	}
	return stays
}
