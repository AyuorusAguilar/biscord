import { Archivo_Black, Barlow_Condensed } from "next/font/google";
import Navbar from "./_components/Navbar";
import { CURRENT_USER } from "./_data/currentUser";
import "./globals.css";
import styles from "./layout.module.css";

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
      <body>
        <Navbar user={CURRENT_USER} />
        <div className={styles.content}>{children}</div>
      </body>
    </html>
  );
}
