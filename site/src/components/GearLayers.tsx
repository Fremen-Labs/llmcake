import { gearOverlays, overlayStyle, type AnchorNudge, type AvatarFit } from "@/assets/gear/catalog";

function Glyph({ id }: { id: string }) {
  switch (id) {
    case "chef-hat":
      return (
        <>
          <rect x="3" y="3" width="10" height="6" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="6" width="2" height="3" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="12" y="6" width="2" height="3" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="9" width="10" height="3" fill="#f3e6d3" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "studio-headphones":
      return (
        <>
          <rect x="1" y="4" width="3" height="9" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="12" y="4" width="3" height="9" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "sparkle-tattoo":
      return (
        <>
          <rect x="7" y="3" width="2" height="2" fill="#ffc82c" />
          <rect x="5" y="5" width="6" height="2" fill="#ffc82c" />
          <rect x="7" y="7" width="2" height="4" fill="#ffc82c" />
        </>
      );
    case "pixel-heart-tattoo":
      return (
        <>
          <rect x="4" y="4" width="3" height="2" fill="#ff4d8d" />
          <rect x="9" y="4" width="3" height="2" fill="#ff4d8d" />
          <rect x="3" y="6" width="10" height="3" fill="#ff4d8d" />
          <rect x="5" y="9" width="6" height="2" fill="#ff4d8d" />
          <rect x="7" y="11" width="2" height="2" fill="#ff4d8d" />
        </>
      );
    case "arcade-sleeve-tattoo":
      return (
        <>
          <rect x="2" y="4" width="3" height="3" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="11" y="4" width="3" height="3" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="6" y="8" width="4" height="3" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "cozy-apron":
      return (
        <>
          <rect x="5" y="1" width="2" height="3" fill="#ffe0a3" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="1" width="2" height="3" fill="#ffe0a3" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="4" width="10" height="10" fill="#ffe0a3" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="6" y="8" width="4" height="3" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "strawberry-bomber":
      return (
        <>
          <rect x="2" y="3" width="12" height="10" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="3" width="3" height="10" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="11" y="3" width="3" height="10" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "cargo-pants":
      return (
        <>
          <rect x="3" y="3" width="10" height="3" fill="#6f7d52" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="6" width="4" height="8" fill="#6f7d52" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="6" width="4" height="8" fill="#6f7d52" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "pleated-skirt":
      return (
        <>
          <rect x="4" y="3" width="8" height="3" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="6" width="12" height="8" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="5" y="6" width="2" height="8" fill="#fff7ea" />
          <rect x="9" y="6" width="2" height="8" fill="#2ec4ff" />
        </>
      );
    case "cozy-joggers":
      return (
        <>
          <rect x="3" y="3" width="10" height="3" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="6" width="4" height="7" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="6" width="4" height="7" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "desk-plant":
      return (
        <>
          <rect x="5" y="2" width="6" height="4" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="6" width="2" height="3" fill="#6b4423" />
          <rect x="4" y="9" width="8" height="5" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "golden-whisk":
      return (
        <>
          <rect x="7" y="2" width="2" height="8" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="4" y="3" width="8" height="1" fill="#ffc82c" />
          <rect x="5" y="10" width="6" height="4" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "skateboard":
      return (
        <>
          <rect x="1" y="6" width="14" height="3" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="10" width="2" height="2" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="11" y="10" width="2" height="2" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "arcade-cabinet":
      return (
        <>
          <rect x="4" y="1" width="8" height="14" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="5" y="3" width="6" height="4" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "bonsai-kit":
      return (
        <>
          <rect x="7" y="6" width="2" height="5" fill="#6b4423" />
          <rect x="4" y="2" width="8" height="5" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="4" y="11" width="8" height="3" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "electric-guitar":
      return (
        <>
          <rect x="7" y="1" width="2" height="7" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="4" y="8" width="8" height="6" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "ball-cap":
      return (
        <>
          <rect x="4" y="4" width="8" height="5" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="9" width="12" height="3" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="3" width="2" height="2" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "round-glasses":
      return (
        <>
          <rect x="1" y="6" width="6" height="5" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="6" width="6" height="5" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="8" width="2" height="1" fill="#2a1b2e" />
        </>
      );
    case "jean-vest":
      return (
        <>
          <rect x="3" y="2" width="3" height="3" fill="#3a5c8c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="10" y="2" width="3" height="3" fill="#3a5c8c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="4" y="4" width="8" height="3" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="6" width="10" height="8" fill="#3a5c8c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="8" width="2" height="2" fill="#ffc82c" />
        </>
      );
    case "crumb-tattoo":
      return (
        <>
          <rect x="6" y="6" width="4" height="4" fill="#ffc82c" />
          <rect x="7" y="5" width="2" height="1" fill="#ffc82c" />
          <rect x="7" y="10" width="2" height="1" fill="#ffc82c" />
        </>
      );
    case "apron-skirt":
      return (
        <>
          <rect x="4" y="3" width="8" height="3" fill="#ffe0a3" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="6" y="4" width="4" height="2" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="6" width="12" height="8" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "coffee-mug":
      return (
        <>
          <rect x="3" y="4" width="8" height="10" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="4" y="5" width="6" height="3" fill="#6b4423" />
          <rect x="11" y="6" width="3" height="5" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "spatula":
      return (
        <>
          <rect x="4" y="1" width="8" height="6" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="6" y="7" width="3" height="8" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "beanie":
      return (
        <>
          <rect x="4" y="4" width="8" height="6" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="4" y="9" width="8" height="3" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "bucket-hat":
      return (
        <>
          <rect x="4" y="4" width="8" height="5" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="9" width="12" height="3" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "visor":
      return (
        <>
          <rect x="2" y="8" width="12" height="3" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "bandana":
      return (
        <>
          <rect x="3" y="6" width="10" height="5" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="12" y="7" width="2" height="3" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "paper-toque":
      return (
        <>
          <rect x="4" y="3" width="8" height="6" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="9" width="10" height="2" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "beret":
      return (
        <>
          <rect x="3" y="5" width="10" height="5" fill="#b42846" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="3" width="2" height="2" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "headband-ears":
      return (
        <>
          <rect x="2" y="3" width="3" height="4" fill="#ffe0a3" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="11" y="3" width="3" height="4" fill="#ffe0a3" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="4" y="7" width="8" height="2" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "party-cone":
      return (
        <>
          <rect x="6" y="2" width="4" height="10" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="5" width="1" height="1" fill="#ff4d8d" />
        </>
      );
    case "chef-cloche":
      return (
        <>
          <rect x="3" y="5" width="10" height="6" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="3" width="2" height="2" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "crown-crumb":
      return (
        <>
          <rect x="2" y="6" width="12" height="5" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="3" width="2" height="4" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="2" width="2" height="5" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="11" y="3" width="2" height="4" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "sleep-mask":
      return (
        <>
          <rect x="2" y="6" width="12" height="4" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="4" y="7" width="3" height="2" fill="#2a1b2e" />
          <rect x="9" y="7" width="3" height="2" fill="#2a1b2e" />
        </>
      );
    case "pixel-shades":
      return (
        <>
          <rect x="1" y="6" width="6" height="4" fill="#2a1b2e" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="6" width="6" height="4" fill="#2a1b2e" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "safety-goggles":
      return (
        <>
          <rect x="2" y="6" width="5" height="4" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="6" width="5" height="4" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "visor-tint":
      return (
        <>
          <rect x="1" y="6" width="14" height="4" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "heart-frames":
      return (
        <>
          <rect x="1" y="6" width="6" height="4" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="6" width="6" height="4" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "earmuffs":
      return (
        <>
          <rect x="1" y="5" width="3" height="6" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="12" y="5" width="3" height="6" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="4" y="5" width="8" height="2" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "gold-monocle":
      return (
        <>
          <rect x="8" y="5" width="5" height="5" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "aviators":
      return (
        <>
          <rect x="1" y="6" width="6" height="4" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="6" width="6" height="4" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "work-shirt":
      return (
        <>
          <rect x="3" y="3" width="10" height="10" fill="#5a6a7a" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="6" width="3" height="2" fill="#fff7ea" />
        </>
      );
    case "hoodie":
      return (
        <>
          <rect x="3" y="2" width="10" height="11" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="6" y="5" width="1" height="4" fill="#fff7ea" />
          <rect x="9" y="5" width="1" height="4" fill="#fff7ea" />
        </>
      );
    case "cardigan":
      return (
        <>
          <rect x="3" y="3" width="10" height="10" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="4" width="2" height="9" fill="#fff7ea" />
        </>
      );
    case "baker-coat":
      return (
        <>
          <rect x="3" y="3" width="10" height="10" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="6" y="6" width="1" height="1" fill="#6b4423" />
          <rect x="9" y="6" width="1" height="1" fill="#6b4423" />
        </>
      );
    case "overalls-bib":
      return (
        <>
          <rect x="4" y="2" width="2" height="4" fill="#3a5c8c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="10" y="2" width="2" height="4" fill="#3a5c8c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="6" width="10" height="7" fill="#3a5c8c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "pinafore":
      return (
        <>
          <rect x="4" y="2" width="2" height="4" fill="#7ec8b0" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="10" y="2" width="2" height="4" fill="#7ec8b0" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="6" width="10" height="7" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "raincoat":
      return (
        <>
          <rect x="3" y="3" width="10" height="10" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="6" width="2" height="2" fill="#ffc82c" />
        </>
      );
    case "puffer-vest":
      return (
        <>
          <rect x="3" y="4" width="10" height="8" fill="#b42846" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="5" width="2" height="6" fill="#6b4423" />
        </>
      );
    case "varsity-letter":
      return (
        <>
          <rect x="2" y="3" width="12" height="10" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="3" width="2" height="10" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="12" y="3" width="2" height="10" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "cape":
      return (
        <>
          <rect x="3" y="3" width="10" height="10" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "trench-coat":
      return (
        <>
          <rect x="3" y="3" width="10" height="10" fill="#c49a6c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="8" width="10" height="2" fill="#6b4423" />
        </>
      );
    case "jean-shorts":
      return (
        <>
          <rect x="3" y="4" width="10" height="3" fill="#3a5c8c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="7" width="4" height="5" fill="#3a5c8c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="7" width="4" height="5" fill="#3a5c8c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "baker-trousers":
      return (
        <>
          <rect x="3" y="3" width="10" height="3" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="6" width="4" height="7" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="6" width="4" height="7" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "track-pants":
      return (
        <>
          <rect x="3" y="3" width="10" height="3" fill="#3a3a42" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="6" width="4" height="7" fill="#3a3a42" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="6" width="4" height="7" fill="#3a3a42" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "overall-pants":
      return (
        <>
          <rect x="3" y="3" width="10" height="3" fill="#3a5c8c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="6" width="4" height="7" fill="#3a5c8c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="6" width="4" height="7" fill="#3a5c8c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "denim-skirt":
      return (
        <>
          <rect x="4" y="3" width="8" height="3" fill="#3a5c8c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="6" width="12" height="7" fill="#3a5c8c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "tennis-skirt":
      return (
        <>
          <rect x="4" y="3" width="8" height="3" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="6" width="12" height="7" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="12" width="12" height="1" fill="#2ec4ff" />
        </>
      );
    case "cargo-shorts":
      return (
        <>
          <rect x="3" y="4" width="10" height="3" fill="#6f7d52" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="7" width="4" height="5" fill="#6f7d52" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="7" width="4" height="5" fill="#6f7d52" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "painter-pants":
      return (
        <>
          <rect x="3" y="3" width="10" height="3" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="6" width="4" height="7" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="6" width="4" height="7" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "tutu":
      return (
        <>
          <rect x="3" y="4" width="10" height="2" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="6" width="12" height="6" fill="#ff8cb4" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "culottes":
      return (
        <>
          <rect x="3" y="4" width="10" height="3" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="7" width="5" height="5" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="7" width="5" height="5" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "skater-skirt":
      return (
        <>
          <rect x="4" y="3" width="8" height="3" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="6" width="12" height="7" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "wide-leg-jeans":
      return (
        <>
          <rect x="3" y="3" width="10" height="3" fill="#3a5c8c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="6" width="5" height="7" fill="#3a5c8c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="6" width="5" height="7" fill="#3a5c8c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "maxi-skirt":
      return (
        <>
          <rect x="4" y="3" width="8" height="3" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="6" width="12" height="8" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "sprinkle-mark":
      return (
        <>
          <rect x="5" y="6" width="2" height="2" fill="#ff4d8d" />
          <rect x="8" y="5" width="2" height="2" fill="#2ec4ff" />
          <rect x="9" y="8" width="2" height="2" fill="#ffc82c" />
        </>
      );
    case "star-stamp":
      return (
        <>
          <rect x="7" y="4" width="2" height="8" fill="#2ec4ff" />
          <rect x="4" y="7" width="8" height="2" fill="#2ec4ff" />
        </>
      );
    case "whisk-tattoo":
      return (
        <>
          <rect x="7" y="3" width="2" height="8" fill="#ffc82c" />
          <rect x="5" y="4" width="6" height="1" fill="#ffc82c" />
        </>
      );
    case "controller-tattoo":
      return (
        <>
          <rect x="4" y="6" width="8" height="4" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "doughnut-crest":
      return (
        <>
          <rect x="5" y="5" width="6" height="6" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="7" width="2" height="2" fill="#fff7ea" />
        </>
      );
    case "arcade-cuff":
      return (
        <>
          <rect x="2" y="7" width="12" height="3" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "rolling-pin-sleeve":
      return (
        <>
          <rect x="6" y="2" width="4" height="12" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="5" y="2" width="6" height="2" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "frosting-sleeve":
      return (
        <>
          <rect x="5" y="2" width="6" height="12" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="5" width="2" height="2" fill="#2ec4ff" />
        </>
      );
    case "recipe-book":
      return (
        <>
          <rect x="4" y="2" width="8" height="12" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="5" y="3" width="6" height="10" fill="#fff7ea" />
        </>
      );
    case "rolling-pin":
      return (
        <>
          <rect x="2" y="7" width="12" height="3" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="7" width="2" height="3" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="12" y="7" width="2" height="3" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "timer-egg":
      return (
        <>
          <rect x="5" y="3" width="6" height="10" fill="#7ec8b0" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="6" y="6" width="4" height="3" fill="#fff7ea" />
        </>
      );
    case "piping-bag":
      return (
        <>
          <rect x="5" y="2" width="6" height="8" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="6" y="10" width="4" height="4" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "cartridge":
      return (
        <>
          <rect x="4" y="2" width="8" height="12" fill="#8c8c94" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="5" y="4" width="6" height="3" fill="#fff7ea" />
        </>
      );
    case "desk-lamp":
      return (
        <>
          <rect x="3" y="2" width="10" height="4" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="6" width="2" height="6" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "mug-warmer":
      return (
        <>
          <rect x="3" y="6" width="10" height="5" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "floppy-disk":
      return (
        <>
          <rect x="4" y="2" width="8" height="12" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="5" y="3" width="6" height="3" fill="#fff7ea" />
        </>
      );
    case "donut-box":
      return (
        <>
          <rect x="3" y="5" width="10" height="8" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="2" width="2" height="3" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "yarn-ball":
      return (
        <>
          <rect x="4" y="3" width="8" height="8" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="11" y="9" width="3" height="4" fill="#ff8cb4" />
        </>
      );
    case "jump-rope":
      return (
        <>
          <rect x="3" y="10" width="2" height="3" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="11" y="10" width="2" height="3" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="4" y="4" width="8" height="2" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "stylus-pen":
      return (
        <>
          <rect x="7" y="2" width="2" height="10" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="12" width="2" height="2" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "handheld-console":
      return (
        <>
          <rect x="4" y="2" width="8" height="12" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="5" y="3" width="6" height="4" fill="#6b4423" />
        </>
      );
    case "paint-palette":
      return (
        <>
          <rect x="3" y="4" width="10" height="8" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="5" y="6" width="2" height="2" fill="#ff4d8d" />
          <rect x="9" y="6" width="2" height="2" fill="#2ec4ff" />
        </>
      );
    case "ukulele":
      return (
        <>
          <rect x="7" y="1" width="2" height="6" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="5" y="7" width="6" height="6" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "fishing-rod":
      return (
        <>
          <rect x="4" y="12" width="2" height="3" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="5" y="3" width="2" height="10" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="3" width="6" height="1" fill="#2ec4ff" />
        </>
      );
    case "keytar":
      return (
        <>
          <rect x="2" y="6" width="12" height="5" fill="#b42846" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="7" width="10" height="2" fill="#fff7ea" />
        </>
      );
    case "trophy-cup":
      return (
        <>
          <rect x="4" y="3" width="8" height="6" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="6" y="9" width="4" height="3" fill="#6b4423" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    default:
      return null;
  }
}

export function GearLayers({
  equippedIds,
  treatIds,
  clip,
  offsets,
  fit,
  baseline,
  skipIds = [],
}: {
  equippedIds: string[];
  treatIds: string[];
  clip: string;
  offsets?: Record<string, AnchorNudge> | null;
  fit?: AvatarFit | null;
  baseline?: AvatarFit | null;
  skipIds?: string[];
}) {
  const showFx = clip === "celebrate" || clip === "victory" || treatIds.length > 0;
  return (
    <>
      <div className="gear-layer gear-layer-aura" aria-hidden="true">
        {treatIds.length ? (
          <div className={`gear-aura${treatIds.includes("frosting-refill") ? " shimmer" : ""}${treatIds.includes("hobby-club") ? " notes" : ""}`} />
        ) : null}
      </div>
      <div className="gear-layer gear-layer-back" aria-hidden="true">
        {equippedIds.map((id) => {
          if (id !== "cape" || skipIds.includes(id)) return null;
          const meta = gearOverlays[id];
          const style = overlayStyle(id, offsets, fit, baseline);
          if (!meta || !style) return null;
          return (
            <svg
              key={id}
              className="gear-item"
              data-sku={id}
              data-slot={meta.slot}
              style={style}
              viewBox="0 0 16 16"
              shapeRendering="crispEdges"
            >
              <Glyph id={id} />
            </svg>
          );
        })}
      </div>
      <div className="gear-layer gear-layer-body" aria-hidden="true">
        {equippedIds.map((id) => {
          if (id === "cape" || skipIds.includes(id)) return null;
          const meta = gearOverlays[id];
          const style = overlayStyle(id, offsets, fit, baseline);
          if (!meta || !style) return null;
          return (
            <svg
              key={id}
              className="gear-item"
              data-sku={id}
              data-slot={meta.slot}
              style={style}
              viewBox="0 0 16 16"
              shapeRendering="crispEdges"
            >
              <Glyph id={id} />
            </svg>
          );
        })}
      </div>
      {showFx ? (
        <div className="gear-layer gear-layer-fx" aria-hidden="true">
          <span className="gear-spark gear-spark-a" />
          <span className="gear-spark gear-spark-b" />
          <span className="gear-spark gear-spark-c" />
        </div>
      ) : null}
    </>
  );
}
