class Solution:
    def permute(self, nums: list[int]) -> list[list[int]]:
        result = []
        
        def backtrack(current_path):
            # Base case: if the current permutation is complete, save a copy
            if len(current_path) == len(nums):
                result.append(current_path[:])
                return
            
            # Explore all choices
            for num in nums:
                # Skip numbers already used in the current path
                if num in current_path:
                    continue
                
                # Make a choice
                current_path.append(num)
                
                # Recurse to build the rest of the permutation
                backtrack(current_path)
                
                # Undo the choice (backtrack) to try the next number
                current_path.pop()
                
        backtrack([])
        return result
