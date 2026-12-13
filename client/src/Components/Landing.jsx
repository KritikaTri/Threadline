import React from 'react';
import { Link } from 'react-router-dom';
import { Box, Button, Container, Stack, Text } from '@chakra-ui/react';
import { EditIcon, ArrowForwardIcon } from '@chakra-ui/icons';

function Landing() {
  return (
    <Container maxW="2xl" mt="3rem" centerContent padding={4}>
      <Box padding={5} bg="gray.800" borderRadius="lg" textAlign="center" color="white" boxShadow="lg">
        <Text fontSize="4xl" fontWeight="bold" mb={5}>
          Welcome to Streak!
        </Text>
        <Text fontSize="lg" paddingBlockEnd={5} color="gray.300">
          A simple chat application written in React, powered by Chakra UI and
          websockets for real-time communication.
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
      </Box>
    </Container>
  );
}

export default Landing;
