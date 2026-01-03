import { VideoInfo, ApiResponse } from '../types';

const API_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080';

export const apiService = {
    getApiUrl: () => API_URL,
    
    async fetchVideos(): Promise<VideoInfo[]> {
        try {
            const response = await fetch(`${API_URL}/api/videos`);
            const data: ApiResponse<VideoInfo> = await response.json();
            
            if (data.success) {
                return data.videos || [];
            } else {
                throw new Error(data.message || 'Failed to load videos');
            }
        } catch (error) {
            throw new Error(`Error fetching videos: ${error instanceof Error ? error.message : 'Unknown error'}`);
        }
    },

    getStreamUrl(video: VideoInfo): string {
        const filename = video.path.split('/').pop() || video.name;
        return `${API_URL}/stream?video=${encodeURIComponent(filename)}`;
    },

    getAdminUrl(): string {
        return `${API_URL}/admin`;
    }
};