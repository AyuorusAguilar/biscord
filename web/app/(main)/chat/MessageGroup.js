import Avatar from "@/app/_components/Avatar";
import { formatTime } from "@/app/_lib/messages";
import styles from "./MessageGroup.module.css";

export default function MessageGroup({ authorName, isMine, sentAt, messages }) {
  const groupClassName = isMine ? `${styles.group} ${styles.mine}` : styles.group;

  return (
    <article className={groupClassName}>
      {!isMine && <Avatar />}
      <div className={styles.body}>
        <p className={styles.meta}>
          <span className={styles.author}>{authorName}</span>
          <time dateTime={sentAt}>{formatTime(sentAt)}</time>
        </p>
        {messages.map((message) => (
          <p key={message.id} className={styles.message}>
            {message.text}
          </p>
        ))}
      </div>
    </article>
  );
}
