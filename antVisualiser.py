import pygame
import sys

# -------------------------
# Pygame Settings
# -------------------------
WINDOW_WIDTH, WINDOW_HEIGHT = 900, 700
ROOM_SIZE = 50        # Default room size
BIG_ROOM_SIZE = 70    # Start/End room size
ANT_SIZE = 12
ANIMATION_STEPS = 30  # Frames per movement
FPS = 60              # Smoother frame rate

# Colors
BACKGROUND_COLOR = (30, 30, 30)
START_COLOR = (0, 255, 127)
END_COLOR = (255, 69, 0)
ROOM_COLOR = (255, 215, 0)
LINE_COLOR = (180, 180, 180)
ANT_COLOR = (255, 255, 255)
TEXT_COLOR = (255, 255, 255)

# Initialize Pygame
pygame.init()
screen = pygame.display.set_mode((WINDOW_WIDTH, WINDOW_HEIGHT))
pygame.display.set_caption("🐜 Lem-in Ant Visualizer")
clock = pygame.time.Clock()

# -------------------------
# 1) Read Lem-in Output
# -------------------------
def read_file(file_path):
    with open(file_path, 'r') as f:
        lines = [line.strip() for line in f if line.strip()]

    num_ants = int(lines[0])
    rooms, paths, moves = {}, [], []
    start_room, end_room = None, None
    i = 1

    while i < len(lines):
        line = lines[i]

        if line.lower().startswith("total turns"):
            break  # Stop reading

        if line.startswith('L'):
            moves.append([(int(l[1:]), r) for l, r in [tk.split('-') for tk in line.split()]])
            i += 1
            continue

        if '-' in line:
            paths.append(tuple(line.split('-')))
            i += 1
            continue

        if line == "##start":
            start_room = lines[i+1].split()[0]
            rooms[start_room] = tuple(map(int, lines[i+1].split()[1:]))
            i += 2
            continue

        if line == "##end":
            end_room = lines[i+1].split()[0]
            rooms[end_room] = tuple(map(int, lines[i+1].split()[1:]))
            i += 2
            continue

        if line.startswith("#"):
            i += 1  # Ignore comments
            continue

        room_data = line.split()
        rooms[room_data[0]] = (int(room_data[1]), int(room_data[2]))
        i += 1

    return num_ants, rooms, start_room, end_room, paths, moves

# -------------------------
# 2) Compute Round Positions
# -------------------------
def build_round_positions(num_ants, start_room, moves):
    current_positions = [start_room] * num_ants
    round_positions = [current_positions[:]]

    for round_moves in moves:
        new_positions = current_positions[:]
        for ant_id, room_name in round_moves:
            new_positions[ant_id - 1] = room_name
        round_positions.append(new_positions)
        current_positions = new_positions
    
    return round_positions

# -------------------------
# 3) Drawing Functions
# -------------------------
def get_room_rect(room_name, rooms, start_room, end_room):
    x, y = rooms[room_name]
    size = BIG_ROOM_SIZE if room_name in {start_room, end_room} else ROOM_SIZE
    return (x * 60, y * 60, size, size)

def get_room_center(room_name, rooms, start_room, end_room):
    x, y = rooms[room_name]
    size = BIG_ROOM_SIZE if room_name in {start_room, end_room} else ROOM_SIZE
    return (x * 60 + size // 2, y * 60 + size // 2)

def draw_rooms(rooms, start_room, end_room):
    for room, pos in rooms.items():
        rect = get_room_rect(room, rooms, start_room, end_room)
        color = START_COLOR if room == start_room else END_COLOR if room == end_room else ROOM_COLOR
        pygame.draw.rect(screen, color, rect, border_radius=10)
        pygame.draw.rect(screen, LINE_COLOR, rect, 3, border_radius=10)

        font = pygame.font.Font(None, 24)
        text = font.render(room, True, TEXT_COLOR)
        screen.blit(text, (rect[0] + 5, rect[1] + 5))

def draw_lines(paths, rooms, start_room, end_room):
    for r1, r2 in paths:
        if r1 in rooms and r2 in rooms:
            pygame.draw.line(screen, LINE_COLOR, get_room_center(r1, rooms, start_room, end_room),
                             get_room_center(r2, rooms, start_room, end_room), 3)

def draw_ants(positions, rooms, start_room, end_room):
    for i, room_name in enumerate(positions):
        if room_name in rooms:
            pygame.draw.circle(screen, ANT_COLOR, get_room_center(room_name, rooms, start_room, end_room), ANT_SIZE)
            font = pygame.font.Font(None, 18)
            screen.blit(font.render(str(i + 1), True, (0, 0, 0)), get_room_center(room_name, rooms, start_room, end_room))

# -------------------------
# 4) Animation
# -------------------------
def animate_transition(rooms, start_room, end_room, from_pos, to_pos):
    for frame in range(ANIMATION_STEPS):
        t = frame / (ANIMATION_STEPS - 1)
        screen.fill(BACKGROUND_COLOR)
        draw_rooms(rooms, start_room, end_room)
        draw_lines(paths, rooms, start_room, end_room)

        for i, (r1, r2) in enumerate(zip(from_pos, to_pos)):
            x1, y1 = get_room_center(r1, rooms, start_room, end_room)
            x2, y2 = get_room_center(r2, rooms, start_room, end_room)
            pygame.draw.circle(screen, ANT_COLOR, (int(x1 + (x2 - x1) * t), int(y1 + (y2 - y1) * t)), ANT_SIZE)

        pygame.display.flip()
        for event in pygame.event.get():
            if event.type == pygame.QUIT:
                pygame.quit()
                sys.exit()
        clock.tick(FPS)

# -------------------------
# 5) Game Loop
# -------------------------
def game_loop(file_path):
    global paths
    num_ants, rooms, start_room, end_room, paths_, moves = read_file(file_path)
    paths = paths_
    round_positions = build_round_positions(num_ants, start_room, moves)
    total_rounds = len(round_positions) - 1
    current_round = 0

    while True:
        screen.fill(BACKGROUND_COLOR)
        draw_rooms(rooms, start_room, end_room)
        draw_lines(paths, rooms, start_room, end_room)
        draw_ants(round_positions[current_round], rooms, start_room, end_room)
        pygame.display.flip()

        for event in pygame.event.get():
            if event.type == pygame.QUIT:
                pygame.quit()
                sys.exit()
            elif event.type == pygame.KEYDOWN:
                if event.key == pygame.K_SPACE:
                    while current_round < total_rounds:
                        animate_transition(rooms, start_room, end_room, round_positions[current_round], round_positions[current_round + 1])
                        current_round += 1
                elif event.key in (pygame.K_RIGHT, pygame.K_DOWN) and current_round < total_rounds:
                    animate_transition(rooms, start_room, end_room, round_positions[current_round], round_positions[current_round + 1])
                    current_round += 1

# Run the game
if __name__ == "__main__":
    game_loop("output.txt")
