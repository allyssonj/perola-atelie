import Link from "next/link";
import { Alert } from "@/components/ui/alert";
import type { Failure } from "@/lib/failure";

/** A lista não carregou (filtro inválido na URL, API fora do ar). */
export function ListFailure({
  failure,
  href,
}: {
  failure: Failure;
  href: string;
}) {
  return (
    <Alert tone="error">
      {Object.values(failure.fieldErrors)[0] ?? failure.message}{" "}
      <Link href={href} className="text-link">
        Recarregar sem filtros
      </Link>
    </Alert>
  );
}
