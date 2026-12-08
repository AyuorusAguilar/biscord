import styles from "./SearchBar.module.css";

export default function SearchBar() {
  return (
    <input
      type="search"
      className={styles.input}
      placeholder="Search friend or server"
      aria-label="Search friend or server"
    />
  );
}