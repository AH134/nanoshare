import { useState } from "react";
import type { LinkPayload } from "#/services/link";
import { useFiles } from "./use-files";

export interface UploadItem {
  id: string;
  fileName: string;
  progress: number | "error";
}

export function useUploadQueue() {
  const { uploadMutation } = useFiles();
  const [uploads, setUploads] = useState<UploadItem[]>([]);

  const uploadFiles = async (
    files: File[],
    linkOptions: LinkPayload,
    onFileSettled: () => void,
  ) => {
    const batch = files.map((file) => ({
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
          setUploads((current) => current.filter((upload) => upload.id !== id));
        }, 5000);
      } catch (err) {
        setUploads((current) =>
          current.map((upload) =>
            upload.id === id ? { ...upload, progress: "error" } : upload,
          ),
        );
        console.error(err);
      } finally {
        onFileSettled();
      }
    }
  };

  return {
    uploads,
    uploadFiles,
    uploadError: {
      isError: uploadMutation.isError,
      error: uploadMutation.error,
    },
  };
}
