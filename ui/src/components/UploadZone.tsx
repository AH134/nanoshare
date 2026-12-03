import { FileText, TriangleAlert, Upload } from "lucide-react";
import { useState } from "react";
import { useDropzone } from "react-dropzone";
import { useFiles } from "#/hooks/use-files";
import type { LinkPayload } from "#/services/link";
import { LinkOptions } from "./LinkOptions";

type UploadItem = {
  id: string;
  fileName: string;
  progress: number;
};

export function UploadZone() {
  const [linkOptions, setLinkOptions] = useState<LinkPayload>({
    maxDownloads: null,
    expiresAt: null,
  });
  const [uploads, setUploads] = useState<UploadItem[]>([]);

  const { uploadMutation } = useFiles();
  const { getRootProps, getInputProps, isDragActive } = useDropzone({
    onDrop: async (acceptedFiles) => {
      const batch = acceptedFiles.map((file) => ({
        id: crypto.randomUUID(),
        file,
      }));

      setUploads((current) => [
        ...current,
        ...batch.map(({ id, file }) => ({
          id: id,
          fileName: file.name,
          progress: 0,
        })),
      ]);

      for (const { id, file } of batch) {
        try {
          await uploadMutation.mutateAsync({
            file,
            linkOptions,
            onProgress: (progress) => {
              setUploads((current) =>
                current.map((upload) =>
                  upload.id === id ? { ...upload, progress } : upload,
                ),
              );
            },
          });
          window.setTimeout(() => {
            setUploads((current) =>
              current.filter((upload) => upload.id !== id),
            );
          }, 5000);
        } catch (err) {
          console.error(err);
        } finally {
          setLinkOptions({
            ...linkOptions,
            maxDownloads: null,
            expiresAt: null,
          });
        }
      }
    },
  });

  return (
    <div className="flex flex-col gap-4">
      {uploadMutation.isError && (
        <div role="alert" className="alert alert-error alert-soft mb-4">
          <TriangleAlert className="size-5" />
          <span>
            {uploadMutation.error?.message ?? "Invalid JSON payload."}
          </span>
        </div>
      )}
      <LinkOptions options={linkOptions} onChange={setLinkOptions} />
      <div
        {...getRootProps()}
        className={`border-2 border-dashed rounded-box py-20 px-4 text-center cursor-pointer transition-colors hover:border-primary/60 hover:bg-primary/10 ${isDragActive ? "border-primary/60 bg-primary/10" : "border-primary/20 bg-base-100"}`}
      >
        <input {...getInputProps()} />
        <div className="flex flex-col items-center gap-3">
          <div className="rounded-full bg-primary/10 p-3">
            <Upload className="size-5 text-primary " />
          </div>
          <div>
            <p className="font-semibold">Drag & drop files here</p>
            <p className="text-sm text-base-content/60">
              or click to browse from your device
            </p>
          </div>
        </div>
      </div>
      {uploads.length > 0 && (
        <ul className="list rounded-box border border-base-300 bg-base-100">
          {uploads.map((upload) => (
            <li className="list-row" key={upload.id}>
              <div className="flex size-10 items-center justify-center rounded-lg bg-primary/10 p-2">
                <FileText className="size-4 text-primary" />
              </div>

              <div className="min-w-0">
                <div className="flex items-center justify-between gap-3">
                  <p className="truncate">{upload.fileName}</p>
                  <span className="shrink-0 text-md text-base-content/80">
                    {upload.progress.toFixed(0)}%
                  </span>
                </div>
                <progress
                  className="progress progress-primary w-full"
                  value={upload.progress}
                  max={100}
                  aria-label={`Uploading ${upload.fileName}`}
                />
              </div>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
