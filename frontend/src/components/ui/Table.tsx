import type { ReactNode } from "react";
import { Button } from "./Button";

export function TableWrap({ children }: { children: ReactNode }) {
  return <div className="table-wrap">{children}</div>;
}

export function Pagination({
  page,
  pageSize,
  total,
  onPageChange,
  labelOf,
}: {
  page: number;
  pageSize: number;
  total: number;
  onPageChange: (page: number) => void;
  labelOf: (from: number, to: number, total: number) => string;
}) {
  const totalPages = Math.max(1, Math.ceil(total / pageSize));
  const from = total === 0 ? 0 : (page - 1) * pageSize + 1;
  const to = Math.min(page * pageSize, total);
  return (
    <div className="pagination">
      <span>{labelOf(from, to, total)}</span>
      <div className="flex gap-2">
        <Button size="sm" disabled={page <= 1} onClick={() => onPageChange(page - 1)}>
          ‹
        </Button>
        <Button size="sm" disabled={page >= totalPages} onClick={() => onPageChange(page + 1)}>
          ›
        </Button>
      </div>
    </div>
  );
}
