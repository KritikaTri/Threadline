import React from 'react';

import { Text, Box } from '@chakra-ui/react';

const ContactList = (contacts, sendMessage, selectedContact) => {
  const contactList = contacts.map(c => {
    const isSelected = c.username === selectedContact;
    const lastActivityLabel = c.last_activity
      ? new Date(c.last_activity * 1000).toDateString()
      : 'No activity yet';

    return (
      <div key={c.username}>
        <Box
          as="button"
          w="100%"
          textAlign={'left'}
          p={3}
          marginTop={1}
          marginBottom={1}
          borderRadius="lg"
          bg={isSelected ? 'purple.600' : 'transparent'}
          _hover={{ bg: isSelected ? 'purple.600' : 'gray.700' }}
          transition="background 0.15s ease"
          onClick={() => sendMessage(c.username)}
        >
          <Text color={isSelected ? 'white' : 'gray.100'} fontWeight={isSelected ? 'semibold' : 'normal'}>
            {c.username}
          </Text>
          <Text as={'sub'} fontSize="xs" color={isSelected ? 'gray.200' : 'gray.400'}>
            {' '}
            {lastActivityLabel}{' '}
          </Text>
        </Box>
      </div>
    );
  });

  return contactList;
};

export default ContactList;
