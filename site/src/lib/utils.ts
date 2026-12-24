import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export function formatCake(amount: number) {
  return `${amount.toLocaleString("en-US")} Cake`;
}

/** Claim bench. Respects the Vite base so GitHub Pages and the local app both resolve. */
export const bakeryPath = `${import.meta.env.BASE_URL}app/`;
