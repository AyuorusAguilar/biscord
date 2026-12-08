import Button from "@/app/_components/Button";
import ActiveFriendTab from "./ActiveFriendTab";
import FriendChip from "./FriendChip";
import styles from "./FriendStrip.module.css";

export default function FriendStrip({ friends, activeFriend }) {
  const otherFriends = friends.filter((friend) => friend.username !== activeFriend?.username);
  const stripClassName = activeFriend ? `${styles.strip} ${styles.withActive}` : styles.strip;

  return (
    <header className={stripClassName}>
      {activeFriend && <ActiveFriendTab />}
      <div className={styles.side}>
        {activeFriend && (
          <div className={styles.info}>
            <h1 className={styles.name}>{activeFriend.name}</h1>
            <span className={styles.status}>
              {activeFriend.isOnline ? activeFriend.status : "Offline"}
            </span>
            <Button variant="ghost">Profile →</Button>
          </div>
        )}
        <nav className={styles.others} aria-label="Friends">
          {otherFriends.map((friend) => (
            <FriendChip
              key={friend.id}
              username={friend.username}
              name={friend.name}
              isOnline={friend.isOnline}
              unreadCount={friend.unreadCount}
            />
          ))}
        </nav>
      </div>
    </header>
  );
}
