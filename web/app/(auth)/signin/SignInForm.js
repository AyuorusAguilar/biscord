"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import Button from "@/app/_components/Button";
import TextField from "@/app/_components/TextField";
import styles from "./SignInForm.module.css";

export default function SignInForm() {
  const router = useRouter();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const canSubmit = username.trim() !== "" && password !== "";

  function handleSubmit(event) {
    event.preventDefault();
    if (!canSubmit) {
      return;
    }
    // TODO: enviar username y password a la API cuando exista (POST /api/login).
    router.push("/friends");
  }

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      <h2 className={styles.title}>Sign in</h2>
      <TextField
        id="username"
        label="Username"
        value={username}
        onChange={setUsername}
        placeholder="jose"
        autoComplete="username"
      />
      <TextField
        id="password"
        label="Password"
        type="password"
        value={password}
        onChange={setPassword}
        placeholder="••••••••"
        autoComplete="current-password"
      />
      <Button type="submit" size="large" isDisabled={!canSubmit}>
        Sign in
      </Button>
      <p className={styles.footer}>
        No account yet?{" "}
        <Link href="/signup" className={styles.link}>
          Create one →
        </Link>
      </p>
    </form>
  );
}
