def id_dict(input):
    ids = {}
    with open(input, 'r') as f: 
        for line in f: 
            key = int(line.strip())
            ids[key] = ids.get(key, 0) + 1
    return ids

def id_prod(ids, maximum=True):
    prod = 1
    for _ in range(3):
        eye_dee = max(ids, key=ids.get) if maximum else min(ids, key=ids.get)
        prod *= eye_dee
        ids.pop(eye_dee) 
    return prod

print(f"Top 3 Prod: {id_prod(id_dict("input.txt"))}\nBottom 3 Prod: {id_prod(id_dict("input.txt"), False)}")
