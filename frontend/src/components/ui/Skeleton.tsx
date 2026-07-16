import type { CSSProperties } from "react";

export function Skeleton({ style }: { style?: CSSProperties }) {
  return <div className="skeleton" style={style} />;
}

export function TableSkeleton({ cols, rows = 4 }: { cols: number; rows?: number }) {
  return (
    <table>
      <tbody>
        {Array.from({ length: rows }).map((_, r) => (
          <tr key={r}>
            {Array.from({ length: cols }).map((__, c) => (
              <td key={c}>
                <Skeleton style={{ width: c === 0 ? "60%" : "80%" }} />
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}
