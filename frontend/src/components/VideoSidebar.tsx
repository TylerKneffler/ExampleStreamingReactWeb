import React from 'react';
import { VideoInfo } from '../types';
import { VideoItem } from './VideoItem';

interface VideoSidebarProps {
    videos: VideoInfo[];
    selectedVideo: VideoInfo | null;
    loading: boolean;
    error: string;
    onVideoSelect: (video: VideoInfo) => void;
    onRefresh: () => void;
}

export const VideoSidebar: React.FC<VideoSidebarProps> = ({
    videos,
    selectedVideo,
    loading,
    error,
    onVideoSelect,
    onRefresh
}) => {
    return (
        <aside className="video-sidebar">
            <div className="sidebar-header">
                <h2>Video Library</h2>
                <button onClick={onRefresh} className="refresh-btn">
                    Refresh
                </button>
            </div>

            {loading && <div className="loading">Loading videos...</div>}
            {error && <div className="error">{error}</div>}

            <div className="video-list">
                {videos.length === 0 && !loading && !error && (
                    <p className="no-videos">No videos available</p>
                )}
                
                {videos.map((video, index) => (
                    <VideoItem
                        key={index}
                        video={video}
                        isSelected={selectedVideo?.name === video.name}
                        onSelect={onVideoSelect}
                    />
                ))}
            </div>
        </aside>
    );
};