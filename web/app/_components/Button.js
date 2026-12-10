import styles from "./Button.module.css";

export default function Button({
  children,
  variant = "primary",
  size = "medium",
  type = "button",
  isDisabled = false,
}) {
  const className = `${styles.button} ${styles[variant]} ${styles[size]}`;

  return (
    <button type={type} className={className} disabled={isDisabled}>
      {children}
    </button>
  );
}
