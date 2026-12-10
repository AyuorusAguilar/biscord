import Link from "next/link";
import styles from "./Logo.module.css";

export default function Logo({ href = "/friends" }) {
  return (
    <Link href={href} className={styles.logo}>
      Biscord
    </Link>
  );
}
