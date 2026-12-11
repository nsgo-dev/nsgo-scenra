<!-- Generated from the linked Kiln library (format: "reference"); do not edit by hand. Run go generate ./cmd/scenra/models after updating Kiln. -->

# Reference format

*.reference.yaml, orthographic reference images placed in model space for kiln compare and kiln fit; make one from a concept sheet with kiln reference <image>.

```text
Axes: +Y up, +Z front. Paths are relative to this file.
Types: s string, i integer, n number, v3 [n,n,n]. ! required, =default, a|b choice.
File: version!:i (1), views!:[View] (each orthographic view once)
View: view!:front|back|right|left|top|bottom, image!:s (PNG or JPEG path), rect:v4 px ([x,y,w,h] sub-rectangle, each side at most 2048; whole image when absent), metresPerPixel!:n m (>0, world size of one pixel), anchor!:Anchor, background:s (#rrggbb of an image without alpha; the rectangle's top-left pixel when absent)
Anchor: pixel!:v2 px ([x,y] from the rectangle's top-left, where point projects), point:v3=[0,0,0] m (model point; its component along the view axis is ignored)
Example:
version: 1
views:
  - view: front
    image: front.png
    metresPerPixel: 0.005
    anchor: {pixel: [128, 240], point: [0, 0, 0]}
  - view: right
    image: side.png
    rect: [0, 0, 256, 256]
    metresPerPixel: 0.005
    anchor: {pixel: [128, 240]}
```
