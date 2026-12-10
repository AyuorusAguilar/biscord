"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import Button from "@/app/_components/Button";
import TextField from "@/app/_components/TextField";
import styles from "../AuthForm.module.css";

export default function SignUpForm() {
  const router = useRouter();
  const [name, setName] = useState("");
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");

  const passwordsMatch = password === confirmPassword;
  const showMismatchError = confirmPassword !== "" && !passwordsMatch;
  const canSubmit =
    name.trim() !== "" &&
    username.trim() !== "" &&
    password !== "" &&
    passwordsMatch;

  function handleSubmit(event) {
    event.preventDefault();
    if (!canSubmit) {
      return;
    }
    // TODO: enviar los datos a la API cuando exista (POST /api/signup).
    router.push("/friends");
  }

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      <h2 className={styles.title}>Sign up</h2>
      <TextField
        id="name"
        label="Name"
        value={name}
        onChange={setName}
        placeholder="Jose"
        autoComplete="name"
      />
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
        autoComplete="new-password"
      />
      <TextField
        id="confirm-password"
        label="Confirm password"
        type="password"
        value={confirmPassword}
        onChange={setConfirmPassword}
        placeholder="••••••••"
        autoComplete="new-password"
      />
      {showMismatchError && (
        <p className={styles.error} role="alert">
          Passwords don’t match.
        </p>
      )}
      <Button type="submit" size="large" isDisabled={!canSubmit}>
        Create account
      </Button>
      <p className={styles.footer}>
        Already have an account?{" "}
        <Link href="/signin" className={styles.link}>
          Sign in →
        </Link>
      </p>
    </form>
  );
}
