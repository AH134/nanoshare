import type { Envelope } from "./client";
import { APIError, request } from "./client";
import type { Link, LinkPayload } from "./link";

export interface UploadedFile {
  id: number;
  originalFilename: string;
  sizeBytes: number;
  mimeType: string;
  uploadedAt: string;
  links: Link[];
}

export async function uploadFile(
  file: File,
  linkOptions: LinkPayload,
  onProgress?: (percent: number) => void,
): Promise<UploadedFile> {
  const formData = new FormData();
  formData.append("file", file);
  formData.append("linkOptions", JSON.stringify(linkOptions));

  return new Promise<UploadedFile>((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    xhr.withCredentials = true;
    xhr.responseType = "json";
    xhr.open("POST", "/api/files");

    xhr.addEventListener("load", () => {
      const res = xhr.response as Envelope<UploadedFile> | null;

      if (res === null) {
        reject(new Error("Upload response was not valid JSON."));
        return;
      }

      if (!res.success) {
        reject(
          new APIError(
            res.error?.code || "UNKNOWN_ERROR",
            res.error?.message || "API request failed.",
            res.error?.fields,
          ),
        );
        return;
      }

      if (res.data === undefined) {
        reject(new Error("Upload response did not include file data."));
        return;
      }

      resolve(res.data);
    });

    xhr.addEventListener("error", () => {
      reject(new Error("A Network error occured during upload."));
    });

    xhr.upload.addEventListener("progress", (event) => {
      if (event.lengthComputable && onProgress) {
        onProgress((event.loaded / event.total) * 100);
      }
    });

    xhr.send(formData);
  });
}

export async function getFiles(): Promise<UploadedFile[]> {
  return request<UploadedFile[]>("/api/files");
}

export async function deleteFile(fileID: number): Promise<void> {
  return request<void>(`/api/files/${fileID}`, {
    method: "DELETE",
  });
}
