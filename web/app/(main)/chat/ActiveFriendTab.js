import Avatar from "@/app/_components/Avatar";
import styles from "./ActiveFriendTab.module.css";

export default function ActiveFriendTab() {
  return (
    <div className={styles.tab}>
      <div className={styles.portrait}>
        <Avatar size="xlarge" />
      </div>
    </div>
  );
}
