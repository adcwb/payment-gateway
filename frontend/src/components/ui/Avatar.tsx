export function Avatar({ name, size = "md" }: { name: string; size?: "sm" | "md" }) {
  const initial = (name.trim()[0] || "?").toUpperCase();
  return <span className={`avatar avatar-${size}`}>{initial}</span>;
}
