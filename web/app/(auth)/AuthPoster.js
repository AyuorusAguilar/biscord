import Avatar from "@/app/_components/Avatar";
import Logo from "@/app/_components/Logo";
import styles from "./AuthPoster.module.css";

export default function AuthPoster() {
  return (
    <section className={styles.poster}>
      <Logo href="/signin" />
      <div className={styles.portraits}>
        <div className={styles.first}>
          <Avatar size="xxlarge" />
        </div>
        <div className={styles.second}>
          <Avatar size="xlarge" />
        </div>
        <div className={styles.third}>
          <Avatar size="large" />
        </div>
      </div>
      <h1 className={styles.headline}>
        Your people.
        <br />
        Your channels.
      </h1>
      <p className={styles.tagline}>
        Chat, servers and voice with the people you actually talk to.
      </p>
    </section>
  );
}
