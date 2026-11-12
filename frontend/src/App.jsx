import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom";
//import CourseCatalog from "./catalog2/CourseCatalog";
import LearningScreen from "./learning/LearningScreen";
import AppShell from "./appshell/AppShell";
import { LearningProvider } from "./appshell/LearningContext";
import Practice from "./practice/Practice";
import LessonsScreen from "./lessons/LessonsScreen";
import GlossaryScreen from "./glossary/GlossaryScreen";
import SettingsScreen from "./settings/SettingsScreen";
import ProgressScreen from "./progress/ProgressScreen";
import ActivityHistoryScreen from "./history/ActivityHistoryScreen";
import LearningListScreen from "./learning-list/LearningListScreen";

import LadyPhotoCoursePlayer from "./learning/LadyPhotoCoursePlayer";

import Sandbox from "./learning/Sandbox";



function App() {
    return (
        <BrowserRouter>
            <LearningProvider>
                <AppShell>
                    <Routes>
                        <Route path="/" element={<Navigate to="/learning" replace />} />
                        {/* <Route path="/" element={<CourseCatalog />} /> */}
                        <Route path="/learning/:id" element={<LearningScreen />} />
                        <Route path="/learning" element={<LearningListScreen />} />
                        <Route path="/lessons" element={<LessonsScreen />} />
                        <Route path="/progress" element={<ProgressScreen />} />
                        <Route path="/history" element={<ActivityHistoryScreen />} />
                        <Route path="/practice" element={<Practice />} />
                        <Route path="/settings" element={<SettingsScreen />} />
                        <Route path="/glossary" element={<GlossaryScreen />} />
                        <Route path="/lady" element={<LadyPhotoCoursePlayer />} />
                        <Route path="/sandbox" element={<Sandbox />} />

                    </Routes>
                </AppShell>
            </LearningProvider>
        </BrowserRouter>
    );
}

export default App;