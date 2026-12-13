import React from 'react';
import { screen } from '@testing-library/react';
import { render } from './test-utils';
import App from './App';

test('renders registration and login links', () => {
  window.history.replaceState({}, '', '/');
  render(<App />);
  expect(screen.getByRole('link', { name: /register/i })).toHaveAttribute('href', '/register');
  expect(screen.getByRole('link', { name: /^login$/i })).toHaveAttribute('href', '/login');
  expect(screen.getByRole('link', { name: 'Star the project on GitHub' })).toHaveAttribute('href', 'https://github.com/KritikaTri/Threadline');
});

test.each([
  ['/login', 'Login'],
  ['/register', 'Register'],
])('renders the form at %s', (route, buttonName) => {
  window.history.replaceState({}, '', route);
  render(<App />);
  expect(screen.getByLabelText('Username')).toBeInTheDocument();
  expect(screen.getByLabelText('Password')).toHaveAttribute('type', 'password');
  expect(screen.getByRole('button', { name: buttonName })).toHaveAttribute('type', 'submit');
});
