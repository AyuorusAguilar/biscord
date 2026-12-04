import styles from "./Avatar.module.css";

export default function Avatar({ size = "small" }) {
  return (
    <div className={`${styles.avatar} ${styles[size]}`} aria-hidden="true">
      <div className={styles.photo}>
        <PersonIcon />
      </div>
    </div>
  );
}

function PersonIcon() {
  return (
    <svg className={styles.icon} viewBox="0 0 24 24">
      <circle cx="12" cy="9" r="4.5" />
      <path d="M3 24c0-5 4-8.5 9-8.5s9 3.5 9 8.5z" />
    </svg>
  );
}
