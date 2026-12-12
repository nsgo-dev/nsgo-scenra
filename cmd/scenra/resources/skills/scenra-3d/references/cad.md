<!-- Generated from the linked Kiln library (format: "cad"); do not edit by hand. Run go generate ./cmd/scenra/models after updating Kiln. -->

# CAD format

*.cad.yaml, exact watertight polyhedral solids.

```text
+Y up (up: z for +Z), +Z front, +X right. Right-handed rotations. revolve, loft, sweep, mesh keep coordinates, others centre at origin along axis or up. One mesh per root part.
Types: s string, b bool, i integer, n number, e number or expression over params ('w/2+1'; + - * / % ^, pi tau e, sin cos tan asin acos atan atan2 sqrt abs floor ceil round deg(x)=x*pi/180 rad(x)=x*180/pi pow hypot clamp min max), v2 [e,e], v3 [e,e,e]; variant keys are e unless typed. Angles rad, *Deg degrees. ! required, =default, a|b alias or choice.
Order: local ops (per child), scale, mirror, rot, move, on, align, ops from first frame: world, pattern. on/align use earlier siblings. Boolean tools union. Cut past faces.
Selectors: name, list (OR), mapping (AND). top/bottom face up/down, sides vertical. top_rim/bottom_rim border top/bottom, outer_rim an outer side. Cut walls are inner.
File: version!:i (1), name:s, units:m|mm|cm|in=m, up:y|z=y, palette:s (.hex), params:{name:e}, materials:{name:Material}|[Material], templates:{name:Template}|[Template], parts!:[Part]
Material: name:s, color:s='#d3d7dd' (#rrggbb[aa]), roughness:n=0.45, metallic:n=0, emissive:s, emissiveIntensity,alpha:n=1, transmission,clearcoat,clearcoatRoughness:n=0, sheen:Sheen, subsurface:Subsurface
Sheen: color:s, strength,roughness:n
Subsurface: color:s, amount,radius:n
Template: name:s, params:{name:e}, parts!:[Part]
Part: name:s, material:s (inherited), primitive|shape:variant, use:s, with:{name:e}, parts|children:[Part] (group), move|pos:v3, rot:v3 (Rz·Ry·Rx), rotDeg:v3, scale:e|v3, mirror:x|y|z|[axes]|[b,b,b] (about origin), on:s|On, align:Align, pattern:Pattern, ops|modifiers:[Op]
 box|cube: size:v3 (or:), width=1, height=1, depth=1
 cylinder: radius=0.5, height=1, segments=32, axis:x|y|z
 cone|frustum: radiusBottom=0.5 (or radius), radiusTop=0, height=1, segments=32, axis:x|y|z
 sphere: radius=0.5, segments=32, rings=16
 torus: majorRadius=0.5, minorRadius=0.15, majorSegments=32, minorSegments=16
 pipe|tube: outerRadius=0.5, innerRadius=0.3, height=1, segments=32, axis:x|y|z
 extrude2d: profile|points!:[v2|Seg]|Shape ([x,y] seen from above, +y back), holes:[[v2|Seg]|Shape], height=1; extruded up
 revolve|lathe: profile|points!:[v2|Seg]|Shape ([r,h]; r=0 closes a pole), segments=32, angle|angleDeg=full; about up
 loft: sections!:[[v3]] (closed loops), closed:b=false
 sweep: profile|points:[v2|Seg]|Shape, radius (or: circle), segments=16, path!:[v3]|Curve, endScale=1, pathScales:[v2] (XY per point, replaces endScale), profileAxis:v3 (initial X), twist|twistDeg=0, closed:b=false
 gear: teeth=12 (>=4), module=0.02, thickness=0.05 (or height), pressureAngle|pressureAngleDeg=20deg, boreRadius|bore=0, boreSegments=24; involute spur
 mesh: file!:s, repair:b=false
 thread: size (ISO M), radius=0.05 (major), turns=4, depth=0 (0: 0.54*pitch), pitch=0.015 (ISO: coarse), length (ISO: 2size), internal:b=false, hand:right|left=right, chamfer:b (ISO: true), segments=24 (ISO: 48), axis:x|y|z; helical
 text: text!:s, size=1 (em), depth=size/5, font:regular|bold|italic|bolditalic|mono|monobold=regular, textAlign:left|center|right=center, segments=4; in XZ, extruded up
Seg: Arc from, or fillet of, the previous point. arc:v2 (end), radius:e, through:v2, cw:b, fillet:e, segments:e=48 (/turn)
Shape: rect:v2, circle:e, slot:v2 ([len,r]), radius:e (rect), center:v2, segments:e=48
Curve: Arc from the plane's +1st axis toward +2nd. arc:e (radius), ellipse:v2 (radii), center:v3=[0,0,0], plane:xy|xz|yz=xy, start,startDeg:e, angle:e=2pi (2pi closes), angleDeg:e, segments:e=32
On: Flush on target's face. target|part!:s (earlier sibling or self), face:top|bottom|left|right|front|back|+y|-y|-x|+x|+z|-z=top, offset:e=0 (gap)
Align: target|part:s (default target of x, y, z), x,y,z:min|center|max|e|AxisAlign
AxisAlign: target|part:s, anchor|from:min|center|max=center, to:min|center|max|e=anchor, offset:e=0
Pattern: kind|type!:linear|radial|grid|points, count:e|v3 (grid: per axis), points:[v3] (offsets), step|offset:v3=[0,0,0], center:b|v3 (true centres; radial: pivot), axis:x|y|z, radius:e=0 (radial), startAngle,startAngleDeg:e, angle:e=2pi (<2pi: both ends), angleDeg:e, rotate:b=true
Op: op|type|kind!:variant, frame:local|world=local
 bevel: edges:EdgeSel=sharp, width!, segments=1, clamp:b=true (fit width)
 shell|solidify: thickness! (inward wall), openTop:b=false, openFaces:FaceSel (faces removed), innerMaterial:s
 inset: faces:FaceSel=all, amount!, depth=0 (>0 pushes in), material:s, sideMaterial:s
 extrude: faces:FaceSel=top, distance! (along face normal), scale=1, material:s, sideMaterial:s
 subsurf: levels=1 (1..4), crease:b=true (keep sharp), smooth:b=true; Catmull-Clark
 remesh: resolution=64 (cells, longest side)
 draft: faces:FaceSel=sides, angle|angleDeg! (>0 narrows up), neutral=bottom
 hull: with part|parts
 union|subtract|intersect: part|target:Part (or), parts|targets:[Part], clearance (grows tools)
EdgeSel: select|kind:all|sharp|vertical|horizontal|top_rim|bottom_rim|outer_rim, axis:x|y|z (edge direction), minAngleDeg:e=30 (sharp), maxAngleDeg:e, material,tag:s, region:Region, minX,maxX,minY,maxY,minZ,maxZ:e, invert:b
Region: min,max:v3, minX,maxX,minY,maxY,minZ,maxZ:e
FaceSel: select|kind:all|top|bottom|sides|rim|cap|planar|front|back|left|right|inner|outer, axis:s, normal:v3, material,tag:s, region:Region, minX,maxX,minY,maxY,minZ,maxZ:e, invert:b
Example:
version: 1
units: mm
params: {w: 80, t: 8}
parts:
  - name: plate
    primitive: box
    size: [w, t, 50]
    ops:
      - {op: bevel, edges: vertical, width: 4}
      - op: subtract
        part: {primitive: cylinder, radius: 4, height: t * 2, pattern: {kind: linear, count: 2, step: [w - 20, 0, 0], center: true}}
  - {name: boss, primitive: cylinder, radius: 10, height: 12, on: plate}
```
