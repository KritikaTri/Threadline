import React from 'react';

import { Box, Text, Link, IconButton, Center, VStack, HStack } from '@chakra-ui/react';
import { FaGithub, FaStar } from 'react-icons/fa';
import { MdFavorite } from 'react-icons/md';
import { SiGo } from 'react-icons/si';

function Footer() {
  return (
    <Box bg="gray.900" py={10} color="white" borderTop="1px" borderColor="gray.700">
      <Center>
        <VStack spacing={4}>
          <Text fontSize="lg" fontWeight="bold">
            Made with <Box as={MdFavorite} color="red.500" display="inline" boxSize="20px" /> by Kritika Tripathi
          </Text>
          <Link href="https://github.com/KritikaTri/Threadline" isExternal aria-label="Star the project on GitHub">
            <HStack spacing={2}>
              <IconButton
                aria-label="GitHub"
                icon={<FaGithub size="20px" />}
                variant="ghost"
                color="gray.300"
                _hover={{ color: 'white' }}
              />
              <Box as={FaStar} color="yellow.400" boxSize="16px" />
              <Text fontSize="sm">Star the project</Text>
            </HStack>
          </Link>
          <HStack spacing={2} color="gray.500">
            <Box as={SiGo} boxSize="14px" />
            <Text fontSize="sm">Powered by Golang</Text>
          </HStack>
        </VStack>
      </Center>
    </Box>
  );
}

export default Footer;
