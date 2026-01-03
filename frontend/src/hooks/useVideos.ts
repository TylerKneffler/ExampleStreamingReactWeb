import { useState, useEffect } from 'react';
import { VideoInfo } from '../types';
import { apiService } from '../services/api';

interface UseVideosResult {
    videos: VideoInfo[];
    selectedVideo: VideoInfo | null;
    loading: boolean;
    error: string;
    selectVideo: (video: VideoInfo) => void;
    fetchVideos: () => Promise<void>;
}

export const useVideos = (): UseVideosResult => {
    const [videos, setVideos] = useState<VideoInfo[]>([]);
    const [selectedVideo, setSelectedVideo] = useState<VideoInfo | null>(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');

    const fetchVideos = async () => {
        try {
            setLoading(true);
            setError('');
            const fetchedVideos = await apiService.fetchVideos();
            setVideos(fetchedVideos);
        } catch (err) {
            setError(err instanceof Error ? err.message : 'Unknown error');
        } finally {
            setLoading(false);
        }
    };

    const selectVideo = (video: VideoInfo) => {
        setSelectedVideo(video);
    };

    useEffect(() => {
        fetchVideos();
    }, []);

    return {
        videos,
        selectedVideo,
        loading,
        error,
        selectVideo,
        fetchVideos
    };
};