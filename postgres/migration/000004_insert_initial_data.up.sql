-- Insert users
INSERT INTO users (email, name) VALUES
('alice@example.com', 'Alice'),
('bob@example.com', 'Bob'),
('carol@example.com', 'Carol'),
('dave@example.com', 'Dave'),
('eve@example.com', 'Eve');

-- Insert events
INSERT INTO events (event_name, start_time, end_time, meeting_id) VALUES
('Project Kickoff', '2025-08-23 09:00:00+00', '2025-08-23 10:00:00+00', 'M001'),
('Design Review', '2025-08-24 11:00:00+00', '2025-08-24 12:00:00+00', 'M002'),
('Sprint Planning', '2025-08-25 14:00:00+00', '2025-08-25 15:00:00+00', 'M003'),
('Retrospective', '2025-08-26 16:00:00+00', '2025-08-26 17:00:00+00', 'M004'),
('Team Lunch', '2025-08-27 12:30:00+00', '2025-08-27 13:30:00+00', 'M005'),
('Client Call', '2025-08-28 10:00:00+00', '2025-08-28 11:00:00+00', 'M006'),
('Demo Day', '2025-08-29 15:00:00+00', '2025-08-29 16:00:00+00', 'M007');

-- Link users to events
INSERT INTO user_event (user_id, event_id) VALUES
(1, 1), -- Alice attends Project Kickoff
(2, 1), -- Bob attends Project Kickoff
(2, 2), -- Bob attends Design Review
(3, 3), -- Carol attends Sprint Planning
(1, 4), -- Alice attends Retrospective
(4, 4), -- Dave attends Retrospective
(5, 5), -- Eve attends Team Lunch
(1, 5), -- Alice attends Team Lunch
(2, 6), -- Bob attends Client Call
(3, 6), -- Carol attends Client Call
(4, 7), -- Dave attends Demo Day
(5, 7), -- Eve attends Demo Day
(1, 2), -- Alice attends Design Review
(3, 5); -- Carol