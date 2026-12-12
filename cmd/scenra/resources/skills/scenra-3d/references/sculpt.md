<!-- Generated from the linked Kiln library (format: "sculpt"); do not edit by hand. Run go generate ./cmd/scenra/models after updating Kiln. -->

# Sculpt format

*.sculpt.yaml, smooth-blended SDF solids meshed watertight.

```text
Axes: +Y up, +Z front, +X right. Lengths m, angles rad.
Types: s string, b bool, i integer, n number, v3 [n,n,n], hex '#rrggbb'. ! required, =default, a|b choice.
n, i take expressions of seed, earlier params, cad functions, rand(lo,hi) randint(lo,hi) jitter(x,d).
Primitives fold in order: union blends by k, subtract and intersect cut with k, paint only colours.
File: version!:i (1), name:s, params:{name:e}, seed:i, palette:s, resolution:i=48 (longest side, 12..1024), triangles:i, smoothness:n=0 (default k), mirror:x|y|z, color:s='#dddad7' (#rrggbb), roughness:n=0.55, metallic:n=0, aoRadius:n, aoStrength:n=1, aoDarken:n=0 (0..1), curvatureRoughness:n=0 (-1..1), materials:[Material], skinBlend:n, colorBlend:n (default k), bones:[Bone] (parents first), groups:[Group], frames:[Frame] (parents first), poses:{name:{name:FramePose}}, primitives!:[Primitive], profiles:[Profile], detail:[Detail] (at most 4 per owner), shapes:[Shape]
Material: Unset keys: the file's. name!:s, color:s, roughness,metallic,aoDarken,curvatureRoughness:n, alpha:n=1, doubleSided,unlit:b, emissive:s, emissiveStrength:n=1, clearcoat,clearcoatRoughness:n, sheen:Sheen, subsurface:Subsurface
Sheen: color:s, strength,roughness:n
Subsurface: amount:n, color:s, radius:n
Bone: name!:s, parent:s (earlier bone), head,tail:v3 m, frame:s, orient:world|bone=world (bone: joint +Y along it, +Z to the front)
Group: Members fold first, joining at the first. No nesting. name!:s, op:union|subtract|intersect=union, k:n (default smoothness), colorBlend:n m, frame:s (members' default), surface:fused|separate=fused (separate: own shells sharing 8M tris; shells..blend need it), shells:group|member=group, resolution:i (each shell's bounds), smooth:i=0, blend:b (fillet by k), detail:[Detail]
Detail: Offsets the surface by amplitude·pattern(-1..1). type!:fbm|ridged|stripes|voronoi|cracks, amplitude!:n (<= scale/2), scale:n (wavelength; or frequency), frequency:n (1/m), octaves:i (1..6; 3 fbm/ridged, else 1), lacunarity:n=2, gain:n=0.5, seed:i=0, dir:v3 (stripes: required), ridge:b (sharpen), invert:b (recess), layer:mesh|normal|both=mesh (normal: map only), region:Region (mask, 1 inside), falloff:n (region edge; default scale), flow:Flow, stretch:n=4 (with flow, 1..16)
Region: Keys as on a primitive of that shape. shape!:sphere|ellipsoid|capsule|box, pos:v3, radius,radiusB:n, radii,size:v3, round:n, a,b:v3, rot:v3 rad
Flow: Exactly one key. tube:b (follow the tube's centre line), axis:v3, toward:v3 (point)
Frame: parent·T(pos)·R(rot)·S(scale); or axes: x or lookAt, with up. name!:s, parent:s (earlier frame), pos:v3 m, rot:v3 rad, x,up,lookAt:v3, scale:n=1
FramePose: Replaces the frame's keys it sets. pos:v3, rot:v3 rad, x,up,lookAt:v3
Primitive: name:s (unique), shape!:variant, op:union|subtract|intersect|paint=union (first must be union), k:n (blend radius; default smoothness), colorBlend:n m, mirror:b (override the file's mirror), material,color:s, bone:s (bone the surface follows), mirrorBone,group,frame:s, sharp:b (crisp creases; pair with k: 0), sharpWith:[s] (earlier primitives), snap:Snap|false, repeat:Repeat, detail:[Detail]
 sphere: pos:v3=[0,0,0], radius!
 ellipsoid: pos:v3=[0,0,0], radii!:v3, rot:v3
 capsule: a!:v3 m, b!:v3 m, radius!, radiusB (at b), rot:v3
 box: pos:v3=[0,0,0], size!:v3, round=0, rot:v3
 torus: pos:v3=[0,0,0], radius! (major), tubeRadius!, rot:v3; ring in XZ
 tube: points:[TubePoint] (or:), from:v3 m (or:), to:v3 m (or:), dir:v3, length m, profile:s, radius:n|[[t,n]], width:n|[[t,n]]=0, twist:n|[[t,n]]=0 rad, bend:v3, segments:i=8 (from only), up:v3, closed:b=false, section:stadium|ellipse|lens|crescent=stadium, edge=0.2, rot:v3, gradient:[[t,s]], bones:[[t,s]], gather:Gather, strands:Strands, locks:Locks, trim:Trim; a profile fills keys left out
 panel: pos:v3=[0,0,0], outline!:[[n]], thickness! m, wrap:[v2], aspect=1, conform, roll=0, trim:Trim, rot:v3
TubePoint: Radius disc swept across half-width width, turned by twist. pos!:v3, radius:n m, width,twist:n=0, snap:Snap|false (false keeps this point), frame,color,bone:s
Snap: Moves pos (capsule a, tube points) to gap from the solid built so far. gap:n=0 m (<0 sinks in), dir:v3 (default: closest point), mode:onto|outside|inside=onto, to:s (group name), reach:n m
Gather: count,depth,flare,falloff,phase:n
Trim: width,inset:n, color:s
Strands: guides!:[[v3]], count!:i (2..256), closed:b, clumps:i, clump:n=0.6, length,flyaway:v2, jitter:n m, seed:i
Locks: pos,radii,crown:v3, around:v2, count!:i (1..256), length:v2 m, lift:n m, flare:n rad, flick:n m, sway:v2, seed:i
Repeat: Copy j gets t=ease(j/(count-1)) of offset, rot, scale, color. count!:i (2..256), offset:v3|[[t,v3]] m, rot:v3|[[t,v3]] rad, scale:n|[[t,n]]=1, pivot:v3 (default centre), color:hex|[[t,hex]] (last copy's), ease:linear|in|out|inOut=linear, along:s|[v3] (tube name or points), t:v2=[0,1] (along: arc-length range), align:tangent|none=tangent (along only), closed:b (along: loop), alternate:Alternate, jitter:Jitter
Alternate: Changes every n-th copy. every:i=2 (2..count), first:i=every-1, offset:v3 m, rot:v3 rad, scale:n, color:s
Jitter: offset,rot:v3, scale,length:n, seed:i
Profile: Curves over t 0..1; radius, width as fractions of length. name!:s, radius,width:n|[[t,n]], twist:n|[[t,n]] rad, section:stadium|ellipse|lens|crescent, edge:n
Shape: A morph target. name!:s, frames:{name:FramePose}, primitives:{name:ShapeEdit}
ShapeEdit: Replaces the keys it sets; move adds to pos, a, b, points. move,pos,rot,a,b,radii,size:v3, radius,radiusB,tubeRadius,round,k:n
Example:
version: 1
resolution: 64
color: '#c8a27a'
mirror: x
primitives:
  - {name: body, shape: ellipsoid, pos: [0, 0.3, 0], radii: [0.25, 0.2, 0.35]}
  - {name: head, shape: sphere, pos: [0, 0.5, 0.3], radius: 0.14}
  - {name: eye, shape: sphere, op: paint, color: '#101010', pos: [0.06, 0.55, 0.42], radius: 0.025}
```
