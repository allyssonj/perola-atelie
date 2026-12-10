import { passwordRules } from "@/features/auth/schemas";

/** Regras da senha, como lista ligada ao campo por `aria-describedby`. */
export function PasswordRules({ id }: { id: string }) {
  return (
    <div id={id} className="rounded-xl bg-secondary px-3.5 py-3 text-small">
      <p className="font-semibold">Como criar uma boa senha</p>
      <ul className="mt-1 list-disc space-y-0.5 pl-5 text-muted-foreground">
        {passwordRules.map((rule) => (
          <li key={rule}>{rule}</li>
        ))}
      </ul>
    </div>
  );
}
