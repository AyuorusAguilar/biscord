import Link from "next/link";
import NavTabs from "./NavTabs";
import SearchBar from "./SearchBar";
import UserCard from "./UserCard";
import styles from "./Navbar.module.css";

export default function Navbar({ user }) {
  return (
    <header className={styles.navbar}>
      <Link href="/friends" className={styles.logo}>
        Biscord
      </Link>
      <NavTabs />
      <div className={styles.actions}>
        <SearchBar />
        <UserCard name={user.name} status={user.status} />
      </div>
    </header>
  );
}