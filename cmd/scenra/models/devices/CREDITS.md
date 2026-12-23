# 3D Device Model Credits

The bundled 3D hardware shells and studio environment map in this directory are derived from open-licensed third-party assets. Each asset retains its original author's license below.

| File | Original work | Author | License | Modifications |
| --- | --- | --- | --- | --- |
| `phone.glb` | [iPhone 18 Pro (`mockup3d-studio`)](https://github.com/thebigskyz/mockup3d-studio) | thebigskyz | [MIT](https://github.com/thebigskyz/mockup3d-studio/blob/main/LICENSE) | Removed brand logo mesh and blended front glass plate; grouped meshes by PBR material role; centered, grounded at Y=0, normalized scale. |
| `tablet.glb` | [iPad Pro 11" (`mockup3d-studio`)](https://github.com/thebigskyz/mockup3d-studio) | thebigskyz | [MIT](https://github.com/thebigskyz/mockup3d-studio/blob/main/LICENSE) | Removed brand logo mesh and blended front glass plate; grouped meshes by PBR material role; centered, grounded at Y=0, normalized scale. |
| `laptop.glb` | [MacBook Pro M3 16 inch 2024](https://sketchfab.com/3d-models/macbook-pro-m3-16-inch-2024-8e34fc2b303144f78490007d91ff57c4) | [jackbaeten](https://sketchfab.com/jackbaeten) | [CC-BY-4.0](https://creativecommons.org/licenses/by/4.0/) | Removed lid brand logo, bottom engraving, micro-screws, and embedded textures; flipped screen V coordinate to standard glTF orientation; decimated high-poly keycaps and internal port cavities; grouped meshes by PBR material role; centered, grounded at Y=0, normalized scale. |
| `monitor.glb` | [Apple Pro Display XDR](https://sketchfab.com/3d-models/d1df9f232006487c90be4adbf9e61bf4) (via Objaverse, ODC-By 1.0) | [CG Asura](https://sketchfab.com/CG.Asura) | [CC-BY-4.0](https://creativecommons.org/licenses/by/4.0/) | Removed control guides, loose cables, and embedded branded textures; rotated display to face +Z; separated front black glass bezel and added calibrated 16:9 planar screen UV quad; decimated rear lattice with sharp edge splits; grouped meshes by PBR material role; centered, grounded at Y=0, normalized scale. |
| `studio.hdr` | [Studio Small 09](https://polyhaven.com/a/studio_small_09) | Poly Haven | [CC0-1.0](https://polyhaven.com/license) | Downsampled equirectangular HDR from 1024×512 to 256×128 for fast IBL loading. |

Hardware names are used solely to attribute the third-party artist models; brand logos and trademarks have been removed and no endorsement is implied.
