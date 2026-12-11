<!-- Generated from the linked Kiln library (format: "texture"); do not edit by hand. Run go generate ./cmd/scenra/models after updating Kiln. -->

# Texture format

*.texture.yaml, tileable procedural PBR layer stacks.

```text
Types: s string, b bool, i integer, n number, v2 [n,n], colours '#rrggbb'. ! required, =default, a|b choice.
Layers apply in order. of, mask and warp name earlier layers, or height, slope, curvature and cavity: maps of the height the layers above left. period counts cells per tile; warp shifts by (field-0.5)*warpAmount.
File: version!:i (1), name:s, size:i|v2=512 (N or [w,h], powers of two 64..4096), seed:i, palette:s (.hex file every colour must be from), color:s='#808080', roughness:n=0.5, metallic:n=0, emissive:s, bump:n=1 (normal strength), occlusion:n=0 (AO from cavity), tone:s (layer shading a basecolor input), wear:Wear, grime:Grime, layers:[Layer] (! unless strips), strips:[Strip] (trim sheet bands, top first, in place of layers)
Wear: Convex edges of a curvature map. color:s, roughness:n=0.3, metallic:n (file's), amount:n, chip:b (recessed chips)
Grime: Hollows of AO and curvature maps. color:s, amount:n
Layer: Its field (0..1 from pattern, then levels smoothstep, pow, steps bands, invert) paints the channels it sets with coverage opacity*mask. name:s (for of, mask, warp and tone), pattern!:variant, seed:i=0 (added to the file's), warp:s, warpAmount:n=1 (cells), levels:v2, pow:n, steps:i, invert:b, mask:s, opacity:n=1, blend:mix|multiply|add|screen|overlay=mix (color, emissive), color:s|[s] (one paints where the field is high, a list is a ramp), roughness,metallic:n|[n], height:n (adds height*field), emissive:s|[s]
 noise: period:i|v2=8
 fbm: period:i|v2=8, octaves:i=4
 voronoi|cells: period:i|v2=8, output:f1|edge|cell=f1
 bricks: period:i|v2=[4,8], offset=0.5, gap=0.05, bevel=0.1, jitter=0, output:height|mask|cell|edge=height; gap, bevel of the shorter side
 tiles: period:i|v2=4, offset=0, gap=0.05, bevel=0.1, jitter=0, output:height|mask|cell|edge=height
 planks: period:i|v2=[2,6], gap=0.03, bevel=0.1, jitter=0, output:height|mask|cell|edge=height; rows staggered at random
 stripes: period:i|v2=[8,0], wave:sine|triangle|saw|square=sine, width=0.5 (square)
 gradient: period:i|v2=4; radial, 1 at cell centres
 scratches: period:i|v2=4, count:i=3, length=0.8, width=0.02, angle=0 rad, jitter=1 (half-turns)
 weave: period:i|v2=32, output:height|weft=height
 sum: of!:[s], weights:[n]=1s, bias=0; bias+weights.of
 product: of!:[s]
Strip: name!:s, height!:i px (power of two >= 64; heights add up to the sheet's), preset:s (or texture), texture:s (*.texture.yaml path), seed:i, scale:n
Example:
version: 1
color: '#8a3b2a'
occlusion: 0.6
layers:
  - {name: brick, pattern: bricks, height: 1}
  - {pattern: bricks, output: cell, color: ['#6e2d20', '#a8543a']}
  - {pattern: bricks, output: mask, invert: true, color: '#b8b0a0', roughness: 0.95}
  - {pattern: fbm, period: 16, height: 0.1, color: '#000000', blend: multiply, opacity: 0.3}
```
