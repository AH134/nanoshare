import { FileText } from "lucide-react";

export interface UploadProgressItemProps {
  fileName: string;
  progress: number | "error";
}

export function UploadProgressItem({
  fileName,
  progress,
}: UploadProgressItemProps) {
  return (
    <li className="list-row">
      <div className="flex size-10 items-center justify-center rounded-lg bg-primary/10 p-2">
        <FileText className="size-4 text-primary" />
      </div>

      <div className="min-w-0">
        <div className="flex items-center justify-between gap-3">
          <p className="truncate">{fileName}</p>
          {progress === "error" ? (
            <span className="badge badge-soft badge-sm badge-error">Error</span>
          ) : (
            <span className="shrink-0 text-md text-base-content/80">
              {progress.toFixed(0)}%
            </span>
          )}
        </div>

        <progress
          className="progress progress-primary w-full"
          value={progress === "error" ? 0 : progress}
          max={100}
          aria-label={`Uploading ${fileName}`}
        />
      </div>
    </li>
  );
}
