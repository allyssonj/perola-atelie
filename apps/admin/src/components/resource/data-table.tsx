"use client";

import type { components } from "@perola-atelie/api-client";
import { Button } from "@perola-atelie/ui/components/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@perola-atelie/ui/components/table";
import {
  type CellData,
  type ColumnDef,
  type RowData,
  type TableFeatures,
  tableFeatures,
  useTable,
} from "@tanstack/react-table";
import {
  ArrowDownIcon,
  ArrowUpDownIcon,
  ArrowUpIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
} from "lucide-react";
import { parseAsInteger, parseAsString, useQueryStates } from "nuqs";
import { PER_PAGE_OPTIONS } from "@/lib/list-params";
import { Busy, useListState } from "./list-state";

declare module "@tanstack/react-table" {
  interface ColumnMeta<
    TFeatures extends TableFeatures,
    TData extends RowData,
    TValue extends CellData = CellData,
  > {
    /** Campo de ordenação da API. Sem ele a coluna não ordena. */
    sort?: string;
  }
}

export const features = tableFeatures({});
export type Column<T extends RowData> = ColumnDef<typeof features, T>;

/** Tabela com ordenação e paginação feitas no servidor; o estado fica na URL. */
export function DataTable<T extends RowData>({
  caption,
  columns,
  data,
  meta,
  empty,
}: {
  caption: string;
  columns: Column<T>[];
  data: T[];
  meta: components["schemas"]["PageMeta"];
  empty: string;
}) {
  const { startTransition } = useListState();
  const [{ sort }, setUrl] = useQueryStates(
    { sort: parseAsString, page: parseAsInteger, perPage: parseAsInteger },
    { shallow: false, history: "push", startTransition },
  );
  const table = useTable({ features, columns, data });

  return (
    <div className="flex flex-col gap-3">
      <Busy>
        <div className="rounded-xl border border-border bg-card">
          <Table>
            <caption className="sr-only">{caption}</caption>
            <TableHeader>
              {table.getHeaderGroups().map((group) => (
                <TableRow key={group.id}>
                  {group.headers.map((header) => {
                    const key = header.column.columnDef.meta?.sort;
                    const direction =
                      sort === key
                        ? "ascending"
                        : sort === `-${key}`
                          ? "descending"
                          : undefined;
                    const Icon =
                      direction === "ascending"
                        ? ArrowUpIcon
                        : direction === "descending"
                          ? ArrowDownIcon
                          : ArrowUpDownIcon;
                    return (
                      <TableHead
                        key={header.id}
                        aria-sort={key ? direction : undefined}
                      >
                        {key ? (
                          <button
                            type="button"
                            onClick={() =>
                              setUrl({
                                sort:
                                  direction === "ascending" ? `-${key}` : key,
                                page: null,
                              })
                            }
                            className="inline-flex items-center gap-1 rounded-sm outline-none hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50"
                          >
                            <table.FlexRender header={header} />
                            <Icon aria-hidden="true" className="size-3.5" />
                          </button>
                        ) : (
                          <table.FlexRender header={header} />
                        )}
                      </TableHead>
                    );
                  })}
                </TableRow>
              ))}
            </TableHeader>
            <TableBody>
              {data.length === 0 ? (
                <TableRow>
                  <TableCell
                    colSpan={columns.length}
                    className="py-10 text-center text-muted-foreground"
                  >
                    {empty}
                  </TableCell>
                </TableRow>
              ) : (
                table.getRowModel().rows.map((row) => (
                  <TableRow key={row.id}>
                    {row.getAllCells().map((cell) => (
                      <TableCell key={cell.id}>
                        <table.FlexRender cell={cell} />
                      </TableCell>
                    ))}
                  </TableRow>
                ))
              )}
            </TableBody>
          </Table>
        </div>
      </Busy>

      <nav
        aria-label="Paginação"
        className="flex flex-wrap items-center justify-between gap-3 text-small"
      >
        <p aria-live="polite" className="text-muted-foreground">
          {meta.total} {meta.total === 1 ? "registro" : "registros"} · página{" "}
          {meta.page} de {Math.max(meta.totalPages, 1)}
        </p>
        <div className="flex items-center gap-2">
          <label className="flex items-center gap-2">
            Por página
            <select
              value={meta.perPage}
              onChange={(event) =>
                setUrl({ perPage: Number(event.target.value), page: null })
              }
              className="h-9 rounded-xl border-2 border-input bg-card px-2 outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
            >
              {PER_PAGE_OPTIONS.map((option) => (
                <option key={option} value={option}>
                  {option}
                </option>
              ))}
            </select>
          </label>
          <Button
            type="button"
            variant="outline"
            size="icon-sm"
            aria-label="Página anterior"
            disabled={meta.page <= 1}
            onClick={() =>
              setUrl({
                // Além do fim (link antigo), volta direto para a última.
                page: Math.min(meta.page - 1, Math.max(meta.totalPages, 1)),
              })
            }
          >
            <ChevronLeftIcon aria-hidden="true" />
          </Button>
          <Button
            type="button"
            variant="outline"
            size="icon-sm"
            aria-label="Próxima página"
            disabled={meta.page >= meta.totalPages}
            onClick={() => setUrl({ page: meta.page + 1 })}
          >
            <ChevronRightIcon aria-hidden="true" />
          </Button>
        </div>
      </nav>
    </div>
  );
}
