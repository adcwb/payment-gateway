import type { ButtonHTMLAttributes } from "react";

export type ButtonVariant = "default" | "primary" | "outline" | "ghost" | "destructive";
export type ButtonSize = "md" | "sm" | "icon";

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
  size?: ButtonSize;
  loading?: boolean;
}

const variantClass: Record<ButtonVariant, string> = {
  default: "",
  primary: "btn-primary",
  outline: "btn-outline",
  ghost: "btn-ghost",
  destructive: "btn-destructive",
};

const sizeClass: Record<ButtonSize, string> = {
  md: "",
  sm: "btn-sm",
  icon: "btn-icon",
};

export function Button({ children, variant = "default", size = "md", loading, className, disabled, ...rest }: ButtonProps) {
  const cls = ["btn", variantClass[variant], sizeClass[size], className].filter(Boolean).join(" ");
  return (
    <button className={cls} disabled={disabled || loading} {...rest}>
      {loading && <span className="btn-spinner" aria-hidden="true" />}
      {children}
    </button>
  );
}
