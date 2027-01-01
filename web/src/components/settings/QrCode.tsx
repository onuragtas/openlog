import { useMemo } from "react";
import { encode } from "uqr";

/** A QR code drawn here. What it says (a sign-in secret) is never sent anywhere to be turned into a picture. */
export function QrCode({ text, label }: { text: string; label: string }) {
  const { size, path } = useMemo(() => {
    const qr = encode(text, { ecc: "M", border: 2 });
    let d = "";
    qr.data.forEach((row, y) => row.forEach((dark, x) => { if (dark) d += `M${x} ${y}h1v1h-1z`; }));
    return { size: qr.size, path: d };
  }, [text]);
  // Always dark on light, whatever the theme: some scanners do not read it the other way round.
  return (
    <svg role="img" aria-label={label} viewBox={`0 0 ${size} ${size}`} shapeRendering="crispEdges" className="size-48 rounded-md bg-white">
      <path d={path} fill="#000" />
    </svg>
  );
}
