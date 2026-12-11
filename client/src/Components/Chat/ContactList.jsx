import React from 'react';

import { Text, Box, Divider } from '@chakra-ui/react';

const ContactList = (contacts, sendMessage, selectedContact) => {
  const contactList = contacts.map(c => {
    const ts = new Date(c.last_activity * 1000);
    const isSelected = c.username === selectedContact;

    return (
      <div key={c.username}>
        <Box
          as="button"
          textAlign={'left'}
          key={c.username}
          p={2}
          marginTop={2}
          marginBottom={2}
          paddingRight={2}
          borderRadius={20}
          borderColor="-moz-initial"
          borderBottomColor={'whiteAlpha.500'}
          bg={isSelected ? 'purple.600' : undefined}
          onClick={() => sendMessage(c.username)}
        >
          <Text color={isSelected ? 'white' : 'gray.100'}> {c.username} </Text>
          <Text as={'sub'} fontSize="xs" color={isSelected ? 'gray.200' : 'gray.400'}>
            {' '}
            {ts.toDateString()}{' '}
          </Text>
        </Box>
        <Divider borderColor="gray.600"></Divider>
      </div>
    );
  });

  return contactList;
};

export default ContactList;
