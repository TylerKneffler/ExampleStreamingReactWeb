export interface VideoInfo {
    name: string;
    size: number;
    uploadTime: string;
    path: string;
}

export interface ApiResponse<T> {
    success: boolean;
    videos?: T[];
    message?: string;
}