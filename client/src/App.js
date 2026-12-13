import React from 'react';
import { BrowserRouter, Routes, Route } from 'react-router-dom';

import { ChakraProvider, Box, Flex } from '@chakra-ui/react';
import theme from './theme';
import { ColorModeSwitcher } from './ColorModeSwitcher';

import Header from './Components/Header';
import Landing from './Components/Landing';
import Register from './Components/Register';
import Login from './Components/Login';
import Chat from './Components/Chat/Chat';
import Footer from './Components/Footer';
import ActivityPage from './Components/Activitypage';

// theme.styles.global['font-family'] = 'roboto';
function App() {
  return (
    <ChakraProvider theme={theme}>
      <Box textAlign="right">
        <ColorModeSwitcher justifySelf="flex-end" />
      </Box>
      <Flex direction="column" minH="100vh" textAlign="center" fontSize="xl">
        <BrowserRouter>
          <Header></Header>
          <Box flex="1">
            <Routes>
              <Route path="/" element={<Landing />} />
              <Route path="/register" element={<Register />} />
              <Route path="/login" element={<Login />} />
              <Route path="/chat" element={<Chat />} />
              <Route path="/activity" element={<ActivityPage/>} />
            </Routes>
          </Box>
          <Footer></Footer>
        </BrowserRouter>
      </Flex>
    </ChakraProvider>
  );
}

export default App;
