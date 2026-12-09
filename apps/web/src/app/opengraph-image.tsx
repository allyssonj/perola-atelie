import { ImageResponse } from "next/og";
import { siteConfig } from "@/config/site";

export const alt = `${siteConfig.name} — ${siteConfig.tagline}`;
export const size = { width: 1200, height: 630 };
export const contentType = "image/png";

const petals = Array.from({ length: 20 }, (_, index) => {
  const angle = (index / 20) * Math.PI * 2;
  return {
    left: 250 + Math.cos(angle) * 232 - 34,
    top: 250 + Math.sin(angle) * 232 - 34,
  };
});

/** Imagem de compartilhamento (WhatsApp, Instagram, Facebook). */
export default function OpengraphImage() {
  return new ImageResponse(
    <div
      style={{
        width: "100%",
        height: "100%",
        display: "flex",
        alignItems: "center",
        justifyContent: "space-between",
        padding: "0 80px",
        background: "#fff3f7",
        color: "#4a1030",
        fontFamily: "serif",
      }}
    >
      <div style={{ display: "flex", flexDirection: "column", width: 560 }}>
        <div
          style={{
            display: "flex",
            fontSize: 26,
            letterSpacing: 5,
            textTransform: "uppercase",
            color: "#a3154d",
          }}
        >
          Crochê feito à mão · Altamira-PA
        </div>
        <div
          style={{
            display: "flex",
            marginTop: 20,
            fontSize: 104,
            lineHeight: 1,
            color: "#d81b60",
          }}
        >
          {siteConfig.name}
        </div>
        <div
          style={{
            display: "flex",
            marginTop: 28,
            fontSize: 40,
            lineHeight: 1.25,
          }}
        >
          Sousplat de crochê para xícara, avulso ou no kit com xícara de louça.
        </div>
      </div>

      <div
        style={{
          display: "flex",
          position: "relative",
          width: 500,
          height: 500,
        }}
      >
        {petals.map((petal) => (
          <div
            key={`${petal.left}-${petal.top}`}
            style={{
              position: "absolute",
              left: petal.left,
              top: petal.top,
              width: 68,
              height: 68,
              borderRadius: 68,
              background: "#fffcfd",
              border: "3px solid #d81b60",
            }}
          />
        ))}
        <div
          style={{
            position: "absolute",
            left: 22,
            top: 22,
            width: 456,
            height: 456,
            borderRadius: 456,
            background: "#d81b60",
          }}
        />
        <div
          style={{
            position: "absolute",
            left: 78,
            top: 78,
            width: 344,
            height: 344,
            borderRadius: 344,
            background: "#ffd1e1",
          }}
        />
        <div
          style={{
            position: "absolute",
            left: 130,
            top: 130,
            width: 240,
            height: 240,
            borderRadius: 240,
            background: "#fffcfd",
            border: "6px solid #c8973e",
          }}
        />
        <div
          style={{
            position: "absolute",
            left: 152,
            top: 152,
            width: 196,
            height: 196,
            borderRadius: 196,
            background: "#6b3f2a",
          }}
        />
      </div>
    </div>,
    size,
  );
}
