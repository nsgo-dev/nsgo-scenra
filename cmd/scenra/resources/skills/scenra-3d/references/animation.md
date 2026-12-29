<!-- Generated from the linked Kiln library (format: "animation"); do not edit by hand. Run go generate ./cmd/scenra/models after updating Kiln. -->

# Animation format

*.animation.yaml, NSGo Game keyframe clips a cutscene's animation track plays.

```text
Times and length s. Values are the scene's own transform fields (x, y, posZ, rotX..rotZ rad, scaleX..scaleZ) or 3D property paths (light.*, camera.*, material.*, morph.*). Types: s string, b bool, i integer, n number, [t] list, {name:t} mapping. ! required.
A track's extrapolate continues past its last key only up to length: a cutscene clip that plays the animation longer without loop holds the value at length, so set length to the time the clip plays and let the keys cover one cycle.
Animation: clips:[ClipKey], events:[Event], length:n, loop:b, name:s, sounds:[SoundKey], tracks:[Track], type!:animation, uid:s, version!:1
ClipKey: clip:s, target:s, time:n
ColorKey: color:s, interp:s, time:n
Event: args:{name:any}, name:s, time:n
FrameKey: frame:s, time:n
Key: in:[n], interp:s, out:[n], time:n, value:n
SoundKey: offset:n, pitch:n, sound:s, time:n, volume:n
Track: capture:b, colors:[ColorKey], cyclesAfter:i, cyclesBefore:i, extrapolate:constant|linear|cycle|cycleOffset|pingPong, extrapolateAfter:constant|linear|cycle|cycleOffset|pingPong, extrapolateBefore:constant|linear|cycle|cycleOffset|pingPong, frames:[FrameKey], keys:[Key], noise:any, property:s, target:s
TrackNoise: amplitude:n, frequency:n, octaves:i, seed:i
Example:
type: animation
version: 1
name: Spin
length: 2
loop: true
tracks:
  - target: wheel
    property: rotZ
    keys: [{time: 0, value: 0}, {time: 2, value: -6.2831855}]
```
