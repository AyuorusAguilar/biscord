import Navbar from "@/app/_components/Navbar";
import { CURRENT_USER } from "@/app/_data/currentUser";
import styles from "./layout.module.css";

export default function MainLayout({ children }) {
  return (
    <>
      <Navbar user={CURRENT_USER} />
      <div className={styles.content}>{children}</div>
    </>
  );
}
