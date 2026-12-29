<!-- Generated from the linked Kiln library (format: "cutscene"); do not edit by hand. Run go generate ./cmd/scenra/models after updating Kiln. -->

# Cutscene format

*.cutscene.yaml, NSGo Game timeline cutscenes of camera, animation and property tracks over a scene.

```text
Durations are Go duration strings such as 1.5s or 250ms. Types: s string, b bool, i integer, n number, [t] list, {name:t} mapping. ! required.
An animation track's clip plays an *.animation.yaml or, on a mesh object, one of its model's own clips by name with gltfClip.
Cutscene: blendOut:s, fit:contain|cover|stretch, group:s, kind:video|timeline, length:s, scene:s, skipAfter:s, skippable:b, source:s, tracks:[Track], transparent:b, version!:2
Clip: action:hold|pan|follow|shot|move|orbit|dolly|useCamera|shake|walk|state|drop|patrol|move3d, animation:s, axis:full|yaw, blend:replace|add, boneMap:s, bulge:n, clipOffset:s, crossfade:s, custom:{name:any}, cutscene:s, decay:n, distance:n, duration!:s, easeIn:s, easeOut:s, easing:linear|easeIn|easeOut|easeInOut|hold|smooth|step|sine_in|sine_out|sine_in_out|quad_in|quad_out|quad_in_out|cubic_in|cubic_out|cubic_in_out|quart_in|quart_out|quart_in_out|quint_in|quint_out|quint_in_out|expo_in|expo_out|expo_in_out|circ_in|circ_out|circ_in_out|back_in|back_out|back_in_out|bounce_in|bounce_out|bounce_in_out|elastic_in|elastic_out|elastic_in_out, endAngle:n, euler:[n], fadeIn:s, fadeOut:s, focalLength:n, fov:n, frequency:n, fromEuler:[n], fromFocalLength:n, fromFov:n, fromLookAt:[n], fromPos:[n], fromRot:[n], fromScale:[n], fromX:n, fromY:n, fromYaw:n, gltfClip:s, gltfSource:s, group:s, height:n, hold:b, id:s, influence:n, keepWorld:b, label:s, line:s, location:s, lookAt:[n], loop:b, mix:replace|add, offset:[n], offsetX:n, offsetY:n, orient:yaw|level|tangent, parent:s, particles:s, particles3d:s, path:s, pole:[n], poleTarget:s, pos:[n], posAmplitude:[n], radius:n, rotAmplitude:[n], rotation:s, scale:s, seed:i, sensorFit:auto|horizontal|vertical, sensorHeight:n, sensorWidth:n, source:s, sourceBoneMap:s, speaker:s, speed:n, start!:s, startAngle:n, state:s, strength:n, target:s, targetPos:[n], toDistance:n, toEuler:[n], toLookAt:[n], toPos:[n], toRot:[n], toScale:[n], toX:n, toY:n, toYaw:n, velocity:[n], volume:n, zoom:n
IKLimit: axis:[n], joint!:s, max!:n, min:n
Marker: args:{name:b|n|s}, at!:s, id:s, name!:s, onSkip:ignore|fire
SpringCollider: object!:s, offset:[n], radius:n
SpringSettings: colliders:[SpringCollider], drag:n, gravity:[n], radius:n, stiffness:n, wind:[n]
Track: axis:x|y|z|-x|-y|-z, chain:[s], clips:[Clip], end:s, expr:s, group:s, id:s, iterations:i, kind!:s, limits:[IKLimit], lower:s, markers:[Marker], name:s, object:s, property:s, restLength:n, root:s, solver:fabrik|ccd, spring:any, target:s, tip:s, tolerance:n, upper:s, vars:{name:s}, volume:xz|x|z|none
Example:
version: 2
kind: timeline
scene: bike.scene.yaml
length: 2s
tracks:
  - id: spin
    kind: animation
    target: bike
    clips:
      - {start: 0s, duration: 2s, animation: spin.animation.yaml}
  - id: walk
    kind: animation
    target: rider
    clips:
      - {start: 0s, duration: 2s, gltfClip: walk, loop: true}
```
