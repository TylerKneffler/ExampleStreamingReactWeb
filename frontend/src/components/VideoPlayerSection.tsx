import React, { useRef } from 'react';
import { VideoInfo } from '../types';
import { apiService } from '../services/api';
import { formatFileSize, formatDate } from '../utils/formatters';

interface VideoPlayerSectionProps {
    selectedVideo: VideoInfo | null;
    videos: VideoInfo[];
    loading: boolean;
}

export const VideoPlayerSection: React.FC<VideoPlayerSectionProps> = ({ selectedVideo, videos, loading }) => {
    const videoRef = useRef<HTMLVideoElement>(null);

    const toggleFullscreen = () => {
        if (videoRef.current) {
            if (document.fullscreenElement) {
                document.exitFullscreen();
            } else {
                videoRef.current.requestFullscreen();
            }
        }
    };

    const togglePictureInPicture = async () => {
        if (videoRef.current) {
            try {
                if (document.pictureInPictureElement) {
                    await document.exitPictureInPicture();
                } else {
                    await videoRef.current.requestPictureInPicture();
                }
            } catch (err) {
                console.error('Picture-in-picture failed:', err);
            }
        }
    };

    const resetVideo = () => {
        if (videoRef.current) {
            videoRef.current.load();
        }
    };

    // Reset video when selection changes
    React.useEffect(() => {
        resetVideo();
    }, [selectedVideo]);

    if (!selectedVideo) {
        return (
            <main className="video-player-section">
                <div className="no-selection">
                    <h2>Select a video to start streaming</h2>
                    <p>Choose a video from the library to begin playback with modern streaming features.</p>
                    
                    {videos.length === 0 && !loading && (
                        <div className="empty-state">
                            <p>No videos available. Upload videos through the admin dashboard:</p>
                            <a 
                                href={apiService.getAdminUrl()} 
                                target="_blank" 
                                rel="noopener noreferrer"
                                className="admin-link"
                            >
                                Open Admin Dashboard
                            </a>
                        </div>
                    )}
                </div>
            </main>
        );
    }

    const streamUrl = apiService.getStreamUrl(selectedVideo);

    return (
        <main className="video-player-section">
            <div className="video-container">
                <div className="video-header">
                    <h2>{selectedVideo.name}</h2>
                    <div className="video-controls">
                        <button onClick={toggleFullscreen} className="control-btn">
                            Fullscreen
                        </button>
                        {document.pictureInPictureEnabled && (
                            <button onClick={togglePictureInPicture} className="control-btn">
                                Picture-in-Picture
                            </button>
                        )}
                    </div>
                </div>
                
                <video
                    ref={videoRef}
                    className="video-player"
                    controls
                    preload="metadata"
                    src={streamUrl}
                >
                    <source src={streamUrl} type="video/mp4" />
                    Your browser does not support the video tag.
                </video>
                
                <div className="video-info">
                    <div className="info-item">
                        <span className="label">Size:</span>
                        <span className="value">{formatFileSize(selectedVideo.size)}</span>
                    </div>
                    <div className="info-item">
                        <span className="label">Uploaded:</span>
                        <span className="value">{formatDate(selectedVideo.uploadTime)}</span>
                    </div>
                    <div className="info-item">
                        <span className="label">Stream URL:</span>
                        <span className="value stream-url">{streamUrl}</span>
                    </div>
                </div>
            </div>
        </main>
    );
};