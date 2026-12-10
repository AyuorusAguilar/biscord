import AuthPoster from "./AuthPoster";
import styles from "./layout.module.css";

export default function AuthLayout({ children }) {
  return (
    <main className={styles.screen}>
      <AuthPoster />
      {children}
    </main>
  );
}
