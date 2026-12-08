import { Archivo_Black, Barlow_Condensed } from "next/font/google";
import "./globals.css";

const displayFont = Archivo_Black({
  variable: "--font-display",
  weight: "400",
  subsets: ["latin"],
});

const condensedFont = Barlow_Condensed({
  variable: "--font-condensed",
  weight: ["400", "500"],
  subsets: ["latin"],
});

export const metadata = {
  title: "Biscord",
  description: "Un chat mas friendly y bonito",
};

export default function RootLayout({ children }) {
  return (
    <html lang="es" className={`${displayFont.variable} ${condensedFont.variable}`}>
      <body>{children}</body>
    </html>
  );
}
