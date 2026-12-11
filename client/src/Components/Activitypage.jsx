import React, { useEffect, useState } from 'react';
import { Box, Text, VStack } from '@chakra-ui/react';
import { WS_URL } from '../api';

const ActivityPage = () => {
  const [activities, setActivities] = useState([]);

  useEffect(() => {
    const ws = new WebSocket(WS_URL);

    ws.onmessage = (event) => {
      const message = JSON.parse(event.data);
      if (message.type === 'activity') {
        setActivities((prevActivities) => [message, ...prevActivities]);
      }
    };

    return () => {
      ws.close();
    };
  }, []);

  return (
    <Box p={4} bg="gray.900" color="white" minHeight="100vh">
      <VStack spacing={4} align="stretch">
        {activities.map((activity, index) => (
          <Box key={index} p={4} bg="gray.800" borderRadius="lg">
            <Text>{activity.username}</Text>
            <Text>{activity.action}</Text>
            <Text fontSize="sm" color="gray.400">{new Date(activity.timestamp * 1000).toLocaleString()}</Text>
            <Text>{activity.details}</Text>
          </Box>
        ))}
      </VStack>
    </Box>
  );
};

export default ActivityPage;
