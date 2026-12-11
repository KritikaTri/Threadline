import React from 'react';

import { Text, Box, Container, Flex, Icon, Link } from '@chakra-ui/react';
import { FaFileDownload } from 'react-icons/fa';
import './Chat.css';

const ChatHistory = (currentUser, chats) => {
  const history = chats.map(m => {
    // incoming message on left side
    let margin = '0%';
    let bgcolor = 'darkgray';
    let textAlign = 'left';

    if (m.from === currentUser) {
      // outgoing message to right
      margin = '20%';
      bgcolor = 'teal.400';
      textAlign = 'right';
    }

    const ts = new Date(m.timestamp * 1000);

    return (
      <Box
        key={m.id}
        textAlign={textAlign}
        width={'80%'}
        p={2}
        marginTop={2}
        marginBottom={2}
        marginLeft={margin}
        paddingRight={2}
        bg={bgcolor}
        borderRadius={20}
      >
        {m.message && <Text color="white"> {m.message} </Text>}
        {m.file_url && (
          <Flex align="center" justify={m.from === currentUser ? 'flex-end' : 'flex-start'} mt={1}>
            <Link href={m.file_url} download={m.file_name} isExternal color="white">
              <Icon as={FaFileDownload} mr={2} />
              {m.file_name || 'Download file'}
            </Link>
          </Flex>
        )}
        <Text as={'sub'} fontSize="xs" color="whiteAlpha.800">
          {' '}
          {ts.toUTCString()}{' '}
        </Text>
      </Box>
    );
  });

  return <Container>{history}</Container>;
};

export default ChatHistory;
