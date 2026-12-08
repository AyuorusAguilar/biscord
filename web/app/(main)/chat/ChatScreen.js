"use client";

import { useSearchParams } from "next/navigation";
import { FRIENDS } from "@/app/_data/friends";
import Conversation from "./Conversation";
import FriendStrip from "./FriendStrip";
import styles from "./ChatScreen.module.css";

export default function ChatScreen() {
  const activeUsername = useSearchParams().get("u");
  const activeFriend = FRIENDS.find((friend) => friend.username === activeUsername);

  return (
    <div className={styles.screen}>
      <FriendStrip friends={FRIENDS} activeFriend={activeFriend} />
      {activeFriend ? (
        <Conversation key={activeFriend.username} friend={activeFriend} />
      ) : (
        <p className={styles.empty}>Pick a friend to start chatting</p>
      )}
    </div>
  );
}
