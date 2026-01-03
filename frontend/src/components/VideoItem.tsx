import React from 'react';
import { VideoInfo } from '../types';
import { formatFileSize, formatDate } from '../utils/formatters';

interface VideoItemProps {
    video: VideoInfo;
    isSelected: boolean;
    onSelect: (video: VideoInfo) => void;
}

export const VideoItem: React.FC<VideoItemProps> = ({ video, isSelected, onSelect }) => {
    return (
        <div
            className={`video-item ${isSelected ? 'selected' : ''}`}
            onClick={() => onSelect(video)}
        >
            <div className="video-item-info">
                <h3 className="video-title">{video.name}</h3>
                <div className="video-meta">
                    <span className="video-size">{formatFileSize(video.size)}</span>
                    <span className="video-date">{formatDate(video.uploadTime)}</span>
                </div>
            </div>
            <div className="video-item-actions">
                {isSelected && (
                    <span className="playing-indicator">▶️ Selected</span>
                )}
            </div>
        </div>
    );
};