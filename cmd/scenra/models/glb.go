package models

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
)

// meshBuilder accumulates indexed triangle geometry (positions, normals, UVs)
// and encodes it into a self-contained binary glTF 2.0 (.glb) buffer.
type meshBuilder struct {
	pos []float32
	nrm []float32
	uv  []float32
	idx []uint32
}

func (m *meshBuilder) vertexCount() uint32 {
	return uint32(len(m.pos) / 3)
}

func (m *meshBuilder) addVertex(px, py, pz, nx, ny, nz, u, v float64) uint32 {
	id := m.vertexCount()
	m.pos = append(m.pos, float32(px), float32(py), float32(pz))
	m.nrm = append(m.nrm, float32(nx), float32(ny), float32(nz))
	m.uv = append(m.uv, float32(u), float32(v))
	return id
}

func (m *meshBuilder) addTri(a, b, c uint32) {
	m.idx = append(m.idx, a, b, c)
}

func (m *meshBuilder) addQuad(a, b, c, d uint32) {
	m.idx = append(m.idx, a, b, c, a, c, d)
}

// rotateX rotates every vertex and normal in m around the line (y=pivotY, z=pivotZ)
// by angleRad radians (right-hand rule around +X).
func (m *meshBuilder) rotateX(pivotY, pivotZ, angleRad float64) {
	cs, sn := math.Cos(angleRad), math.Sin(angleRad)
	for i := 0; i < len(m.pos); i += 3 {
		dy := float64(m.pos[i+1]) - pivotY
		dz := float64(m.pos[i+2]) - pivotZ
		m.pos[i+1] = float32(pivotY + dy*cs - dz*sn)
		m.pos[i+2] = float32(pivotZ + dy*sn + dz*cs)

		ny := float64(m.nrm[i+1])
		nz := float64(m.nrm[i+2])
		m.nrm[i+1] = float32(ny*cs - nz*sn)
		m.nrm[i+2] = float32(ny*sn + nz*cs)
	}
}

// translate shifts every vertex in m by (dx, dy, dz).
func (m *meshBuilder) translate(dx, dy, dz float64) {
	for i := 0; i < len(m.pos); i += 3 {
		m.pos[i] += float32(dx)
		m.pos[i+1] += float32(dy)
		m.pos[i+2] += float32(dz)
	}
}

// minY returns the lowest Y coordinate in m, or 0 if empty.
func (m *meshBuilder) minY() float64 {
	if len(m.pos) == 0 {
		return 0
	}
	lo := float64(m.pos[1])
	for i := 4; i < len(m.pos); i += 3 {
		if y := float64(m.pos[i]); y < lo {
			lo = y
		}
	}
	return lo
}

// roundedRectLoop builds a counter-clockwise 2D perimeter of a rounded rectangle
// centered at (0, 0) of width w, height h, and corner radius r, returning
// (x, y, nx, ny) for each point.
type loopPt struct {
	x, y, nx, ny float64
}

func roundedRectLoop(w, h, r float64, cornerSegs int) []loopPt {
	hw, hh := w/2, h/2
	if r < 0 {
		r = 0
	}
	maxR := math.Min(hw, hh)
	if r > maxR-1e-5 {
		r = math.Max(0, maxR-1e-5)
	}
	if cornerSegs < 1 {
		cornerSegs = 1
	}
	type corner struct {
		cx, cy     float64
		startAngle float64
	}
	corners := [4]corner{
		{hw - r, hh - r, 0},                // top-right: 0 -> pi/2
		{-hw + r, hh - r, math.Pi / 2},     // top-left: pi/2 -> pi
		{-hw + r, -hh + r, math.Pi},        // bottom-left: pi -> 3pi/2
		{hw - r, -hh + r, 3 * math.Pi / 2}, // bottom-right: 3pi/2 -> 2pi
	}
	pts := make([]loopPt, 0, 4*(cornerSegs+1))
	for _, c := range corners {
		for s := 0; s <= cornerSegs; s++ {
			a := c.startAngle + (math.Pi/2)*float64(s)/float64(cornerSegs)
			ca, sa := math.Cos(a), math.Sin(a)
			pts = append(pts, loopPt{
				x:  c.cx + r*ca,
				y:  c.cy + r*sa,
				nx: ca,
				ny: sa,
			})
		}
	}
	return pts
}

// addRoundedBox adds a rounded-rectangle prism centered at (cx, cy, cz) with
// dimensions (w, h, d), XY corner radius cornerR, and front/back edge fillet
// radius bevelR. Normals blend smoothly across the corner arcs and bevels.
func (m *meshBuilder) addRoundedBox(cx, cy, cz, w, h, d, cornerR, bevelR float64, cornerSegs, bevelSegs int) {
	if w <= 0 || h <= 0 || d <= 0 {
		return
	}
	maxBevel := math.Min(d/2-1e-5, math.Min(w, h)/2-1e-5)
	if bevelR > maxBevel {
		bevelR = math.Max(0, maxBevel)
	}
	if bevelR < 1e-6 || bevelSegs < 1 {
		bevelR = 0
		bevelSegs = 0
	}

	type ringSpec struct {
		z     float64
		inset float64
		nr    float64 // radial normal factor
		nz    float64 // z normal component
	}
	var rings []ringSpec
	hd := d / 2
	if bevelSegs > 0 {
		// Back bevel: from back flat edge (theta=pi/2) to side (theta=0).
		for s := bevelSegs; s >= 0; s-- {
			th := (math.Pi / 2) * float64(s) / float64(bevelSegs)
			rings = append(rings, ringSpec{
				z:     -hd + bevelR*(1-math.Sin(th)),
				inset: bevelR * (1 - math.Cos(th)),
				nr:    math.Cos(th),
				nz:    -math.Sin(th),
			})
		}
		// Front bevel: from side (theta=0) to front flat edge (theta=pi/2).
		for s := 0; s <= bevelSegs; s++ {
			th := (math.Pi / 2) * float64(s) / float64(bevelSegs)
			rings = append(rings, ringSpec{
				z:     hd - bevelR*(1-math.Sin(th)),
				inset: bevelR * (1 - math.Cos(th)),
				nr:    math.Cos(th),
				nz:    math.Sin(th),
			})
		}
	} else {
		rings = []ringSpec{
			{z: -hd, inset: 0, nr: 1, nz: 0},
			{z: hd, inset: 0, nr: 1, nz: 0},
		}
	}

	ringVerts := make([][]uint32, len(rings))
	nPts := 4 * (cornerSegs + 1)
	for ri, rg := range rings {
		rw := math.Max(1e-5, w-2*rg.inset)
		rh := math.Max(1e-5, h-2*rg.inset)
		rr := math.Max(0, cornerR-rg.inset)
		loop := roundedRectLoop(rw, rh, rr, cornerSegs)
		vs := make([]uint32, len(loop))
		for pi, pt := range loop {
			u := (pt.x + w/2) / w
			v := (h/2 - pt.y) / h
			vs[pi] = m.addVertex(
				cx+pt.x, cy+pt.y, cz+rg.z,
				pt.nx*rg.nr, pt.ny*rg.nr, rg.nz,
				u, v,
			)
		}
		ringVerts[ri] = vs
	}

	// Stitch adjacent rings (CCW outward).
	for ri := 0; ri+1 < len(rings); ri++ {
		r0, r1 := ringVerts[ri], ringVerts[ri+1]
		for pi := 0; pi < nPts; pi++ {
			pj := (pi + 1) % nPts
			// r0 has lower z, r1 has higher z; loop goes CCW around +Z.
			// Outward normal points radially out -> (r0[pi], r0[pj], r1[pj]) and (r0[pi], r1[pj], r1[pi]).
			m.addQuad(r0[pi], r0[pj], r1[pj], r1[pi])
		}
	}

	// Front cap (+Z, CCW when viewed from +Z).
	frontRing := rings[len(rings)-1]
	frontLoop := roundedRectLoop(math.Max(1e-5, w-2*frontRing.inset), math.Max(1e-5, h-2*frontRing.inset), math.Max(0, cornerR-frontRing.inset), cornerSegs)
	frontCenter := m.addVertex(cx, cy, cz+hd, 0, 0, 1, 0.5, 0.5)
	frontCap := make([]uint32, len(frontLoop))
	for pi, pt := range frontLoop {
		u := (pt.x + w/2) / w
		v := (h/2 - pt.y) / h
		frontCap[pi] = m.addVertex(cx+pt.x, cy+pt.y, cz+hd, 0, 0, 1, u, v)
	}
	for pi := 0; pi < nPts; pi++ {
		pj := (pi + 1) % nPts
		m.addTri(frontCenter, frontCap[pi], frontCap[pj])
	}

	// Back cap (-Z, CCW when viewed from -Z, so reversed order).
	backRing := rings[0]
	backLoop := roundedRectLoop(math.Max(1e-5, w-2*backRing.inset), math.Max(1e-5, h-2*backRing.inset), math.Max(0, cornerR-backRing.inset), cornerSegs)
	backCenter := m.addVertex(cx, cy, cz-hd, 0, 0, -1, 0.5, 0.5)
	backCap := make([]uint32, len(backLoop))
	for pi, pt := range backLoop {
		u := (w/2 - pt.x) / w
		v := (h/2 - pt.y) / h
		backCap[pi] = m.addVertex(cx+pt.x, cy+pt.y, cz-hd, 0, 0, -1, u, v)
	}
	for pi := 0; pi < nPts; pi++ {
		pj := (pi + 1) % nPts
		m.addTri(backCenter, backCap[pj], backCap[pi])
	}
}

// addRoundedScreen adds a flat +Z-facing rounded-rectangle display quad centered
// at (cx, cy, cz) with planar glTF UVs: (0,0) top-left to (1,1) bottom-right.
func (m *meshBuilder) addRoundedScreen(cx, cy, cz, w, h, cornerR float64, cornerSegs int) {
	if w <= 0 || h <= 0 {
		return
	}
	loop := roundedRectLoop(w, h, cornerR, cornerSegs)
	center := m.addVertex(cx, cy, cz, 0, 0, 1, 0.5, 0.5)
	vs := make([]uint32, len(loop))
	for i, pt := range loop {
		u := (pt.x + w/2) / w
		v := (h/2 - pt.y) / h
		vs[i] = m.addVertex(cx+pt.x, cy+pt.y, cz, 0, 0, 1, u, v)
	}
	n := len(vs)
	for i := 0; i < n; i++ {
		m.addTri(center, vs[i], vs[(i+1)%n])
	}
}

// addBox adds a crisp flat-shaded axis-aligned box centered at (cx, cy, cz).
func (m *meshBuilder) addBox(cx, cy, cz, w, h, d float64) {
	hw, hh, hd := w/2, h/2, d/2
	x0, x1 := cx-hw, cx+hw
	y0, y1 := cy-hh, cy+hh
	z0, z1 := cz-hd, cz+hd
	face := func(p0, p1, p2, p3 [3]float64, nx, ny, nz float64) {
		v0 := m.addVertex(p0[0], p0[1], p0[2], nx, ny, nz, 0, 1)
		v1 := m.addVertex(p1[0], p1[1], p1[2], nx, ny, nz, 1, 1)
		v2 := m.addVertex(p2[0], p2[1], p2[2], nx, ny, nz, 1, 0)
		v3 := m.addVertex(p3[0], p3[1], p3[2], nx, ny, nz, 0, 0)
		m.addQuad(v0, v1, v2, v3)
	}
	// +Z front
	face([3]float64{x0, y0, z1}, [3]float64{x1, y0, z1}, [3]float64{x1, y1, z1}, [3]float64{x0, y1, z1}, 0, 0, 1)
	// -Z back
	face([3]float64{x1, y0, z0}, [3]float64{x0, y0, z0}, [3]float64{x0, y1, z0}, [3]float64{x1, y1, z0}, 0, 0, -1)
	// +X right
	face([3]float64{x1, y0, z1}, [3]float64{x1, y0, z0}, [3]float64{x1, y1, z0}, [3]float64{x1, y1, z1}, 1, 0, 0)
	// -X left
	face([3]float64{x0, y0, z0}, [3]float64{x0, y0, z1}, [3]float64{x0, y1, z1}, [3]float64{x0, y1, z0}, -1, 0, 0)
	// +Y top
	face([3]float64{x0, y1, z1}, [3]float64{x1, y1, z1}, [3]float64{x1, y1, z0}, [3]float64{x0, y1, z0}, 0, 1, 0)
	// -Y bottom
	face([3]float64{x0, y0, z0}, [3]float64{x1, y0, z0}, [3]float64{x1, y0, z1}, [3]float64{x0, y0, z1}, 0, -1, 0)
}

// addCylinderZ adds a closed cylinder centered at (cx, cy, cz) oriented along Z.
func (m *meshBuilder) addCylinderZ(cx, cy, cz, r, d float64, segs int) {
	if r <= 0 || d <= 0 || segs < 6 {
		return
	}
	z0, z1 := cz-d/2, cz+d/2
	ring0 := make([]uint32, segs)
	ring1 := make([]uint32, segs)
	for i := 0; i < segs; i++ {
		a := 2 * math.Pi * float64(i) / float64(segs)
		ca, sa := math.Cos(a), math.Sin(a)
		ring0[i] = m.addVertex(cx+r*ca, cy+r*sa, z0, ca, sa, 0, float64(i)/float64(segs), 0)
		ring1[i] = m.addVertex(cx+r*ca, cy+r*sa, z1, ca, sa, 0, float64(i)/float64(segs), 1)
	}
	for i := 0; i < segs; i++ {
		j := (i + 1) % segs
		m.addQuad(ring0[i], ring0[j], ring1[j], ring1[i])
	}
	// +Z cap
	cFront := m.addVertex(cx, cy, z1, 0, 0, 1, 0.5, 0.5)
	fCap := make([]uint32, segs)
	for i := 0; i < segs; i++ {
		a := 2 * math.Pi * float64(i) / float64(segs)
		ca, sa := math.Cos(a), math.Sin(a)
		fCap[i] = m.addVertex(cx+r*ca, cy+r*sa, z1, 0, 0, 1, 0.5+0.5*ca, 0.5-0.5*sa)
	}
	for i := 0; i < segs; i++ {
		m.addTri(cFront, fCap[i], fCap[(i+1)%segs])
	}
	// -Z cap
	cBack := m.addVertex(cx, cy, z0, 0, 0, -1, 0.5, 0.5)
	bCap := make([]uint32, segs)
	for i := 0; i < segs; i++ {
		a := 2 * math.Pi * float64(i) / float64(segs)
		ca, sa := math.Cos(a), math.Sin(a)
		bCap[i] = m.addVertex(cx+r*ca, cy+r*sa, z0, 0, 0, -1, 0.5-0.5*ca, 0.5-0.5*sa)
	}
	for i := 0; i < segs; i++ {
		m.addTri(cBack, bCap[(i+1)%segs], bCap[i])
	}
}

// addCylinderX adds a closed cylinder centered at (cx, cy, cz) oriented along X (e.g., laptop hinge).
func (m *meshBuilder) addCylinderX(cx, cy, cz, r, length float64, segs int) {
	if r <= 0 || length <= 0 || segs < 6 {
		return
	}
	x0, x1 := cx-length/2, cx+length/2
	ring0 := make([]uint32, segs)
	ring1 := make([]uint32, segs)
	for i := 0; i < segs; i++ {
		a := 2 * math.Pi * float64(i) / float64(segs)
		ca, sa := math.Cos(a), math.Sin(a)
		// Around +X: (y=cos, z=sin) goes CCW when viewed from +X.
		ring0[i] = m.addVertex(x0, cy+r*ca, cz+r*sa, 0, ca, sa, 0, float64(i)/float64(segs))
		ring1[i] = m.addVertex(x1, cy+r*ca, cz+r*sa, 0, ca, sa, 1, float64(i)/float64(segs))
	}
	for i := 0; i < segs; i++ {
		j := (i + 1) % segs
		m.addQuad(ring0[i], ring0[j], ring1[j], ring1[i])
	}
	// +X cap
	cPos := m.addVertex(x1, cy, cz, 1, 0, 0, 0.5, 0.5)
	pCap := make([]uint32, segs)
	for i := 0; i < segs; i++ {
		a := 2 * math.Pi * float64(i) / float64(segs)
		pCap[i] = m.addVertex(x1, cy+r*math.Cos(a), cz+r*math.Sin(a), 1, 0, 0, 0.5, 0.5)
	}
	for i := 0; i < segs; i++ {
		m.addTri(cPos, pCap[i], pCap[(i+1)%segs])
	}
	// -X cap
	cNeg := m.addVertex(x0, cy, cz, -1, 0, 0, 0.5, 0.5)
	nCap := make([]uint32, segs)
	for i := 0; i < segs; i++ {
		a := 2 * math.Pi * float64(i) / float64(segs)
		nCap[i] = m.addVertex(x0, cy+r*math.Cos(a), cz+r*math.Sin(a), -1, 0, 0, 0.5, 0.5)
	}
	for i := 0; i < segs; i++ {
		m.addTri(cNeg, nCap[(i+1)%segs], nCap[i])
	}
}

// addCylinderY adds a closed cylinder centered at (cx, cy, cz) oriented along Y (e.g., rubber feet).
func (m *meshBuilder) addCylinderY(cx, cy, cz, r, height float64, segs int) {
	if r <= 0 || height <= 0 || segs < 6 {
		return
	}
	y0, y1 := cy-height/2, cy+height/2
	ring0 := make([]uint32, segs)
	ring1 := make([]uint32, segs)
	for i := 0; i < segs; i++ {
		a := 2 * math.Pi * float64(i) / float64(segs)
		ca, sa := math.Cos(a), math.Sin(a)
		// Around +Y: (x=sin, z=cos) goes CCW when viewed from +Y.
		ring0[i] = m.addVertex(cx+r*sa, y0, cz+r*ca, sa, 0, ca, float64(i)/float64(segs), 0)
		ring1[i] = m.addVertex(cx+r*sa, y1, cz+r*ca, sa, 0, ca, float64(i)/float64(segs), 1)
	}
	for i := 0; i < segs; i++ {
		j := (i + 1) % segs
		m.addQuad(ring0[i], ring0[j], ring1[j], ring1[i])
	}
	// +Y cap
	cTop := m.addVertex(cx, y1, cz, 0, 1, 0, 0.5, 0.5)
	tCap := make([]uint32, segs)
	for i := 0; i < segs; i++ {
		a := 2 * math.Pi * float64(i) / float64(segs)
		tCap[i] = m.addVertex(cx+r*math.Sin(a), y1, cz+r*math.Cos(a), 0, 1, 0, 0.5, 0.5)
	}
	for i := 0; i < segs; i++ {
		m.addTri(cTop, tCap[i], tCap[(i+1)%segs])
	}
	// -Y cap
	cBot := m.addVertex(cx, y0, cz, 0, -1, 0, 0.5, 0.5)
	bCap := make([]uint32, segs)
	for i := 0; i < segs; i++ {
		a := 2 * math.Pi * float64(i) / float64(segs)
		bCap[i] = m.addVertex(cx+r*math.Sin(a), y0, cz+r*math.Cos(a), 0, -1, 0, 0.5, 0.5)
	}
	for i := 0; i < segs; i++ {
		m.addTri(cBot, bCap[(i+1)%segs], bCap[i])
	}
}

// addRingZ adds a hollow circular ring (outerR > innerR) centered at (cx, cy, cz)
// oriented along Z, useful for raised metallic camera lens rings.
func (m *meshBuilder) addRingZ(cx, cy, cz, innerR, outerR, d float64, segs int) {
	if outerR <= innerR || innerR <= 0 || d <= 0 || segs < 8 {
		return
	}
	z0, z1 := cz-d/2, cz+d/2
	o0, o1 := make([]uint32, segs), make([]uint32, segs)
	i0, i1 := make([]uint32, segs), make([]uint32, segs)
	fo, fi := make([]uint32, segs), make([]uint32, segs)
	bo, bi := make([]uint32, segs), make([]uint32, segs)
	for k := 0; k < segs; k++ {
		a := 2 * math.Pi * float64(k) / float64(segs)
		ca, sa := math.Cos(a), math.Sin(a)
		ox, oy := cx+outerR*ca, cy+outerR*sa
		ix, iy := cx+innerR*ca, cy+innerR*sa
		o0[k] = m.addVertex(ox, oy, z0, ca, sa, 0, 0, 0)
		o1[k] = m.addVertex(ox, oy, z1, ca, sa, 0, 1, 0)
		i0[k] = m.addVertex(ix, iy, z0, -ca, -sa, 0, 0, 0)
		i1[k] = m.addVertex(ix, iy, z1, -ca, -sa, 0, 1, 0)
		fo[k] = m.addVertex(ox, oy, z1, 0, 0, 1, 0.5, 0.5)
		fi[k] = m.addVertex(ix, iy, z1, 0, 0, 1, 0.5, 0.5)
		bo[k] = m.addVertex(ox, oy, z0, 0, 0, -1, 0.5, 0.5)
		bi[k] = m.addVertex(ix, iy, z0, 0, 0, -1, 0.5, 0.5)
	}
	for k := 0; k < segs; k++ {
		n := (k + 1) % segs
		// Outer wall
		m.addQuad(o0[k], o0[n], o1[n], o1[k])
		// Inner wall (inward facing)
		m.addQuad(i0[n], i0[k], i1[k], i1[n])
		// +Z front annulus
		m.addQuad(fi[k], fo[k], fo[n], fi[n])
		// -Z back annulus
		m.addQuad(bo[k], bi[k], bi[n], bo[n])
	}
}

// encodeGLB encodes the accumulated geometry into a valid glTF 2.0 binary (.glb).
func (m *meshBuilder) encodeGLB() []byte {
	vCount := len(m.pos) / 3
	iCount := len(m.idx)
	if vCount == 0 || iCount == 0 {
		return nil
	}
	minPos := [3]float32{m.pos[0], m.pos[1], m.pos[2]}
	maxPos := [3]float32{m.pos[0], m.pos[1], m.pos[2]}
	for i := 3; i < len(m.pos); i += 3 {
		for k := 0; k < 3; k++ {
			v := m.pos[i+k]
			if v < minPos[k] {
				minPos[k] = v
			}
			if v > maxPos[k] {
				maxPos[k] = v
			}
		}
	}

	var bin bytes.Buffer
	posOff := bin.Len()
	_ = binary.Write(&bin, binary.LittleEndian, m.pos)
	posLen := bin.Len() - posOff

	nrmOff := bin.Len()
	_ = binary.Write(&bin, binary.LittleEndian, m.nrm)
	nrmLen := bin.Len() - nrmOff

	uvOff := bin.Len()
	_ = binary.Write(&bin, binary.LittleEndian, m.uv)
	uvLen := bin.Len() - uvOff

	idxOff := bin.Len()
	_ = binary.Write(&bin, binary.LittleEndian, m.idx)
	idxLen := bin.Len() - idxOff

	for bin.Len()%4 != 0 {
		bin.WriteByte(0)
	}

	doc := map[string]any{
		"asset": map[string]any{"version": "2.0", "generator": "scenra"},
		"scene": 0,
		"scenes": []any{
			map[string]any{"nodes": []int{0}},
		},
		"nodes": []any{
			map[string]any{"mesh": 0},
		},
		"meshes": []any{
			map[string]any{
				"primitives": []any{
					map[string]any{
						"attributes": map[string]int{
							"POSITION":   0,
							"NORMAL":     1,
							"TEXCOORD_0": 2,
						},
						"indices": 3,
						"mode":    4,
					},
				},
			},
		},
		"buffers": []any{
			map[string]any{"byteLength": bin.Len()},
		},
		"bufferViews": []any{
			map[string]any{"buffer": 0, "byteOffset": posOff, "byteLength": posLen, "target": 34962},
			map[string]any{"buffer": 0, "byteOffset": nrmOff, "byteLength": nrmLen, "target": 34962},
			map[string]any{"buffer": 0, "byteOffset": uvOff, "byteLength": uvLen, "target": 34962},
			map[string]any{"buffer": 0, "byteOffset": idxOff, "byteLength": idxLen, "target": 34963},
		},
		"accessors": []any{
			map[string]any{
				"bufferView":    0,
				"componentType": 5126, // FLOAT
				"count":         vCount,
				"type":          "VEC3",
				"min":           []float32{minPos[0], minPos[1], minPos[2]},
				"max":           []float32{maxPos[0], maxPos[1], maxPos[2]},
			},
			map[string]any{
				"bufferView":    1,
				"componentType": 5126, // FLOAT
				"count":         vCount,
				"type":          "VEC3",
			},
			map[string]any{
				"bufferView":    2,
				"componentType": 5126, // FLOAT
				"count":         vCount,
				"type":          "VEC2",
			},
			map[string]any{
				"bufferView":    3,
				"componentType": 5125, // UNSIGNED_INT
				"count":         iCount,
				"type":          "SCALAR",
			},
		},
	}

	jsonBytes, _ := json.Marshal(doc)
	for len(jsonBytes)%4 != 0 {
		jsonBytes = append(jsonBytes, ' ')
	}

	totalLen := uint32(12 + 8 + len(jsonBytes) + 8 + bin.Len())
	var out bytes.Buffer
	out.Grow(int(totalLen))
	// GLB Header: magic, version=2, length
	_ = binary.Write(&out, binary.LittleEndian, uint32(0x46546C67))
	_ = binary.Write(&out, binary.LittleEndian, uint32(2))
	_ = binary.Write(&out, binary.LittleEndian, totalLen)
	// JSON chunk
	_ = binary.Write(&out, binary.LittleEndian, uint32(len(jsonBytes)))
	_ = binary.Write(&out, binary.LittleEndian, uint32(0x4E4F534A))
	out.Write(jsonBytes)
	// BIN chunk
	_ = binary.Write(&out, binary.LittleEndian, uint32(bin.Len()))
	_ = binary.Write(&out, binary.LittleEndian, uint32(0x004E4942))
	out.Write(bin.Bytes())
	return out.Bytes()
}
