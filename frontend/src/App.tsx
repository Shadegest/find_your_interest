import React from "react";
import { BrowserRouter, Routes, Route } from "react-router-dom"; 
import Navbar from "./components/NavBar"; //ProtectedRoute
import ProtectedRoute from "./components/ProtectedRoute"; 
import './App.css';

import Login from "./pages/Login";
import Register from "./pages/Register";
import Recommendations from "./pages/Recommendations";
import Connections from "./pages/Connections";
import ChatW from "./pages/ChatW";
import ProfileBio from "./pages/ProfilePage";
import UserProfile from "./pages/UserProfile";
import UserProfileW from "./pages/UserProfileW";
import Users from "./pages/Users";
import ProfileForm from "./pages/ProfileForm";
import Chats from "./pages/Chats";
import Profile from "./pages/Profile";
import Home from "./pages/Home";
import { PhotoGalleryPage } from "./pages/PhotoGallery";

function App() {
  return (
    <BrowserRouter>

      {/* Navbar visible on all pages */}
      <Navbar />
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/login" element={<Login />} />
        <Route path="/register" element={<Register />} />
        <Route path="/connections" element={<ProtectedRoute><Connections /></ProtectedRoute>} />
      
        <Route path="/recommendations" element={<ProtectedRoute><Recommendations /></ProtectedRoute>} />
        
        <Route path="/chat" element={<ProtectedRoute><ChatW /></ProtectedRoute>} />
        <Route path="/chat/:recipientId" element={<ProtectedRoute><ChatW /></ProtectedRoute>} />
        <Route path="/users/:id/profile" element={<ProtectedRoute><UserProfileW /></ProtectedRoute>} />
        <Route path="/users/:id" element={<ProtectedRoute><Users /></ProtectedRoute>} />
        <Route path="/users/:id/bio" element={<ProtectedRoute><ProfileBio /></ProtectedRoute>} />
        <Route path="/users" element={<ProtectedRoute><Users /></ProtectedRoute>} /> 
        
        <Route path="/me" element={<ProtectedRoute><Users /></ProtectedRoute>} /> 
        
        <Route path="/me/bio" element={<ProtectedRoute><ProfileBio /></ProtectedRoute>} />
        <Route path="/me/photos" element={<ProtectedRoute><PhotoGalleryPage /></ProtectedRoute>} />
        <Route path="/me/profile" element={<ProtectedRoute><UserProfile /></ProtectedRoute>} />
        <Route path="/profile/edit" element={<ProtectedRoute><ProfileForm /></ProtectedRoute>} />
        <Route path="/chats" element={<ProtectedRoute><Chats /></ProtectedRoute>} />
        <Route path="/profile" element={<ProtectedRoute><Profile /></ProtectedRoute>} />

      </Routes>
    </BrowserRouter>
  );
}

export default App;


