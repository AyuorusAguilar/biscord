import styles from "./FriendSection.module.css";

export default function FriendSection({ title, count, emptyText, children }) {
  const isEmpty = count === 0;

  return (
    <section className={styles.section}>
      <h2 className={styles.heading}>
        {title} - {count}
      </h2>
      {isEmpty ? (
        <p className={styles.empty}>{emptyText}</p>
      ) : (
        <div className={styles.grid}>{children}</div>
      )}
    </section>
  );
}