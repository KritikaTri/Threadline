import React from 'react';
import { Link } from 'react-router-dom';
import {
  Box, Button, Container, Grid, Heading, Text, Stack, Icon, VStack,
} from '@chakra-ui/react';
import { FaRobot, FaSearch, FaFileAlt, FaUserFriends } from 'react-icons/fa';
import { ArrowForwardIcon, EditIcon } from '@chakra-ui/icons';

const Feature = ({ title, text, icon }) => (
  <VStack
    align="start"
    spacing={4}
    bg="whiteAlpha.100"
    p={6}
    borderRadius="lg"
    transition="all 0.3s"
    _hover={{ transform: 'translateY(-5px)', boxShadow: 'lg' }}
  >
    <Icon as={icon} w={10} h={10} color="purple.400" />
    <Text fontWeight="bold" fontSize="xl">{title}</Text>
    <Text color="gray.300">{text}</Text>
  </VStack>
);

function Landing() {
  return (
    <Box bg="gray.900" color="white">
      <Box bg="gray.800" py={20}>
        <Container maxW="container.lg" centerContent>
          <Heading as="h1" size="2xl" textAlign="center" mb={5}>
            Welcome to <Text as="span" color="purple.400">Streak</Text>
          </Heading>
          <Text fontSize="xl" textAlign="center" color="gray.300" maxW="2xl" mb={8}>
            A real-time chat app with an AI chatbot, semantic search over your chat
            history, and file sharing &mdash; built with React, Go and websockets.
          </Text>
          <Stack direction="row" spacing={7} justify="center">
            <Link to="register">
              <Button
                size="lg"
                leftIcon={<EditIcon />}
                colorScheme="purple"
                variant="solid"
              >
                Register
              </Button>
            </Link>
            <Link to="login">
              <Button
                size="lg"
                rightIcon={<ArrowForwardIcon />}
                colorScheme="purple"
                variant="outline"
              >
                Login
              </Button>
            </Link>
          </Stack>
        </Container>
      </Box>

      <Box py={20}>
        <Container maxW="container.xl">
          <VStack spacing={16}>
            <Heading as="h2" size="xl" textAlign="center">
              Why Choose Streak?
            </Heading>
            <Grid templateColumns={{ base: '1fr', md: '1fr 1fr' }} gap={8}>
              <Feature
                icon={FaRobot}
                title="AI Chatbot"
                text="Get instant answers from an AI assistant built right into your conversations."
              />
              <Feature
                icon={FaSearch}
                title="Semantic Search"
                text="Find past conversations by meaning, not just keywords, across your entire chat history."
              />
              <Feature
                icon={FaFileAlt}
                title="File Sharing"
                text="Share files with contacts directly in the chat, backed by cloud storage."
              />
              <Feature
                icon={FaUserFriends}
                title="Real-Time Chat"
                text="Connect with contacts instantly over websockets for a snappy chat experience."
              />
            </Grid>
          </VStack>
        </Container>
      </Box>
    </Box>
  );
}

export default Landing;
