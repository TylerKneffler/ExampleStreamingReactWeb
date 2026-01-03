import React from 'react';

interface HeaderProps {
    title?: string;
    subtitle?: string;
}

export const Header: React.FC<HeaderProps> = ({ 
    title = "Video Streaming Platform", 
    subtitle = "Select and stream videos with modern playback features" 
}) => {
    return (
        <header className="app-header">
            <h1>{title}</h1>
            <p>{subtitle}</p>
        </header>
    );
};