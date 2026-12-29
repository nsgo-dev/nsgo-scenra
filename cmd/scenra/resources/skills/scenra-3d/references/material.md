<!-- Generated from the linked Kiln library (format: "material"); do not edit by hand. Run go generate ./cmd/scenra/models after updating Kiln. -->

# Material format

*.material.yaml, NSGo Game surface materials a scene object names with material: <path>.

```text
Colours are CSS colours such as '#rrggbb'; factors run 0..1. Types: s string, b bool, i integer, n number, [t] list, {name:t} mapping. ! required.
The raster renderers draw every key. Path tracing shades the rasterizer's metallic-roughness model from baseColor, texture, procedural, metallic, roughness, clearcoat, clearcoatRoughness, sheen, subsurface, transmission, ior, emissive, opacity, alpha, doubleSided, unlit, vertexColors, filter, repeat, uv (triplanar included) and the normal, orm, metallic, roughness and emissive maps; it ignores the other keys, including anisotropy, blend, toon shading, toon, outline, rim, backlight and shader.
On an object with a model or gridMap, material replaces every glTF material, textures included; add materialOverlay: true to the object to keep them and lay only the file's shading, toon, outline and rim over each.
Material: alpha:any, ambientOcclusion:any, anisotropy:any, backlight:any, baseColor:s, bevel:any, blend:s, clearcoat:n, clearcoatMap:any, clearcoatNormalMap:any, clearcoatRoughness:n, clearcoatRoughnessMap:any, cull:s, depth:any, depthLayer:n, displacement:any, dithering:b, doubleSided:b, emissive:s, emissiveMap:any, emissiveStrength:n, filter:s, flatShading:b, heightMap:any, ior:n, metallic:n, metallicMap:s, name:s, noFog:b, noToneMap:b, normalMap:any, opacity:n, ormMap:s, ormMapUV:any, outline:any, params:any, procedural:any, repeat:b, rim:any, roughness:n, roughnessMap:s, shader:s, shaderGraph:s, shading:s, sheen:any, specular:any, subsurface:any, texture:s, textureUV:any, tintMask:any, toon:any, transmission:n, transmissionMap:any, type!:material, uid:s, unlit:b, uv:any, version!:1, vertexColors:b, vertexInputs:[s], volume:any
AlphaSettings: cutoff:n, mode:s
AmbientOcclusionSettings: color:s, radius:n, samples:i, strength:n
AnisotropySettings: map:any, rotation:n, strength:n
BacklightSettings: color:s, strength:n
BevelSettings: radius:n, samples:i
DepthSettings: test:b, write:s
DisplacementMap: midlevel:n, scale:n, texture:s, vector:b
HeightMap: maxLayers:i, minLayers:i, scale:n, texture:s
OutlineSettings: color:s, space:s, width:n, widthMap:any, widthVertexChannel:s
OutlineWidthMap: channel:s, texture:s
ProceduralTexture: colors:[s], direction:s, kind:s, octaves:i, scale:n, seed:i, size:i
RimSettings: amount:n, tint:n
ShaderParams: bool:{name:b}, color:{name:s}, float:{name:n}, texture:{name:ShaderTexture}, texturePrecision:{name:s}, vec2:{name:[n]}, vec3:{name:[n]}, vec4:{name:[n]}
ShaderTexture: s|{colorSpace:srgb|linear, path!:s}
SheenSettings: color:s, colorMap:any, roughness:n, roughnessMap:any, strength:n
SpecularSettings: color:s, colorMap:any, factor:n, map:any
SubsurfaceSettings: amount:n, color:s, radius:n
TextureMap: repeat:b, scale:n, strength:n, texture:s, uv:any, uvSet:i
TextureUV: offset:[n], rotation:n, scale:[n], uvSet:i
TintMask: colors:[s], texture:s
ToonFaceShadowSettings: forward:[n], node:s, right:[n], smoothness:n, texture:s
ToonSettings: bands:n, faceShadow:any, ramp:s, rampRange:lit|full, rim:n, rimColor:s, rimLightingMix:n, rimSmoothness:n, rimThreshold:n, shadowColor:s, shadowColorKeyOnly:b, smoothness:n, specular:s, specularSize:n, specularSmoothness:n, specularStrands:b, threshold:n
UVSettings: offset:[n], scale:[n], triplanar:b
UVTransform: offset:[n], rotation:n, scale:[n]
VolumeSettings: attenuationColor:s, attenuationDistance:n, thickness:n, thicknessMap:any
Example:
type: material
version: 1
name: Glass
baseColor: '#dfe8ee'
roughness: 0.05
transmission: 0.9
ior: 1.5
```
