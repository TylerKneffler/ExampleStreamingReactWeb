import React from 'react';
import './styles/App.css';
import { Header, VideoSidebar, VideoPlayerSection } from './components';
import { useVideos } from './hooks';

const App: React.FC = () => {
    const {
        videos,
        selectedVideo,
        loading,
        error,
        selectVideo,
        fetchVideos
    } = useVideos();

    return (
        <div className="app">
            <Header />
            
            <div className="app-content">
                <VideoSidebar 
                    videos={videos}
                    selectedVideo={selectedVideo}
                    loading={loading}
                    error={error}
                    onVideoSelect={selectVideo}
                    onRefresh={fetchVideos}
                />
                
                <VideoPlayerSection 
                    selectedVideo={selectedVideo}
                    videos={videos}
                    loading={loading}
                />
            </div>
        </div>
    );
};

export default App;