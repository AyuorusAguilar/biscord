import Link from "next/link";
import Button from "@/app/_components/Button";
import FriendCard from "@/app/_components/FriendCard";
import FriendRequestCard from "@/app/_components/FriendRequestCard";
import FriendSection from "@/app/_components/FriendSection";
import PageHeader from "@/app/_components/PageHeader";
import { FRIENDS, FRIEND_REQUESTS } from "@/app/_data/friends";
import styles from "./page.module.css";

export default function FriendsPage() {
  const onlineFriends = FRIENDS.filter((friend) => friend.isOnline);
  const offlineFriends = FRIENDS.filter((friend) => !friend.isOnline);

  return (
    <main className={styles.page}>
      <PageHeader title="Friends">
        <Button>Add friend</Button>
      </PageHeader>

      <FriendSection
        title="Requests"
        count={FRIEND_REQUESTS.length}
        emptyText="No pending requests"
      >
        {FRIEND_REQUESTS.map((request) => (
          <FriendRequestCard key={request.id} name={request.name} username={request.username} />
        ))}
      </FriendSection>

      <FriendSection title="Online" count={onlineFriends.length} emptyText="Nobody is online">
        {renderFriendCards(onlineFriends)}
      </FriendSection>

      <FriendSection title="Offline" count={offlineFriends.length} emptyText="Nobody is offline">
        {renderFriendCards(offlineFriends)}
      </FriendSection>
    </main>
  );
}

function renderFriendCards(friends) {
  return friends.map((friend) => (
    <Link key={friend.id} href={`/chat?u=${friend.username}`}>
      <FriendCard
        name={friend.name}
        status={friend.status}
        isOnline={friend.isOnline}
        unreadCount={friend.unreadCount}
      />
    </Link>
  ));
}
