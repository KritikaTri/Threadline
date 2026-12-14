import React, { Component } from 'react';
import axios from 'axios';

import {
  Container,
  FormControl,
  FormLabel,
  FormErrorMessage,
  FormHelperText,
  Box,
  Input,
  InputGroup,
  InputRightElement,
  Stack,
  Button,
  Heading,
  Text,
  VStack,
} from '@chakra-ui/react';

import { EditIcon, ViewIcon, ViewOffIcon } from '@chakra-ui/icons';
import { Navigate } from 'react-router-dom';
import { API_BASE_URL } from '../api';

class Register extends Component {
  constructor(props) {
    super(props);
    this.state = {
      username: '',
      password: '',
      message: '',
      isInvalid: false,
      endpoint: `${API_BASE_URL}/register`,
      redirect: false,
      redirectTo: '/chat?u=',
      showPassword: false,
    };
  }

  // on change of input, set the value to the message state
  onChange = event => {
    const { name, value } = event.target;
    if (name === 'username') {
      if (/[^a-zA-Z0-9]/.test(value)) {
        this.setState({ message: 'Username cannot contain special characters', isInvalid: true });
        return;
      }
      this.setState({ isInvalid: false, message: '' });
    }
    this.setState({ [name]: value });
  };

  togglePasswordVisibility = () => {
    this.setState(prevState => ({ showPassword: !prevState.showPassword }));
  };

  onSubmit = async e => {
    e.preventDefault();

    if (/[^a-zA-Z0-9]/.test(this.state.username)) {
      this.setState({ message: 'Username cannot contain special characters', isInvalid: true });
      return;
    }

    try {
      const res = await axios.post(this.state.endpoint, {
        username: this.state.username,
        password: this.state.password,
      }, { withCredentials: true });

      console.log('register', res);
      if (res.status) {
        const redirectTo = this.state.redirectTo + this.state.username;
        this.setState({ redirect: true, redirectTo });
      } else {
        // on failed
        this.setState({ message: res.data.message, isInvalid: true });
      }
    } catch (error) {
      console.log(error);
      this.setState({ message: 'something went wrong', isInvalid: true });
    }
  };

  render() {
    if (this.state.redirect) {
      return <Navigate to={this.state.redirectTo} replace={true} />;
    }

    return (
      <Box bg="gray.900" minH="80vh" py={{ base: 10, md: 20 }}>
        <Container maxW="md">
          <VStack spacing={8} align="stretch">
            <VStack spacing={2} align="center">
              <Heading color="white">Create Your Account</Heading>
              <Text color="gray.400">Join Streak and start chatting today!</Text>
            </VStack>
            <Box bg="gray.800" borderRadius="xl" p={8} boxShadow="xl">
              <form onSubmit={this.onSubmit}>
                <Stack spacing={6}>
                  <FormControl isInvalid={this.state.isInvalid}>
                    <FormLabel color="gray.300">Username</FormLabel>
                    <Input
                      type="text"
                      placeholder="Username (letters and numbers only)"
                      name="username"
                      value={this.state.username}
                      onChange={this.onChange}
                      bg="gray.700"
                      color="white"
                      border="none"
                      _placeholder={{ color: 'gray.400' }}
                      _focus={{ borderColor: 'purple.400', boxShadow: '0 0 0 1px #9F7AEA' }}
                    />
                    {this.state.isInvalid && (
                      <FormErrorMessage>{this.state.message}</FormErrorMessage>
                    )}
                  </FormControl>
                  <FormControl>
                    <FormLabel color="gray.300">Password</FormLabel>
                    <InputGroup>
                      <Input
                        type={this.state.showPassword ? 'text' : 'password'}
                        placeholder="Password"
                        name="password"
                        value={this.state.password}
                        onChange={this.onChange}
                        bg="gray.700"
                        color="white"
                        border="none"
                        _placeholder={{ color: 'gray.400' }}
                        _focus={{ borderColor: 'purple.400', boxShadow: '0 0 0 1px #9F7AEA' }}
                      />
                      <InputRightElement>
                        <Button
                          h="1.5rem"
                          size="sm"
                          onClick={this.togglePasswordVisibility}
                          bg="transparent"
                          aria-label={this.state.showPassword ? 'Hide password' : 'Show password'}
                        >
                          {this.state.showPassword ? (
                            <ViewOffIcon color="gray.400" />
                          ) : (
                            <ViewIcon color="gray.400" />
                          )}
                        </Button>
                      </InputRightElement>
                    </InputGroup>
                    <FormHelperText color="gray.500">use a dummy password</FormHelperText>
                  </FormControl>
                  <Button
                    size="lg"
                    leftIcon={<EditIcon />}
                    colorScheme="purple"
                    variant="solid"
                    type="submit"
                  >
                    Register
                  </Button>
                </Stack>
              </form>
            </Box>
          </VStack>
        </Container>
      </Box>
    );
  }
}

export default Register;
