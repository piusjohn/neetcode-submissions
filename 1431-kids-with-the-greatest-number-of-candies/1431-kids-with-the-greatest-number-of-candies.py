class Solution:
    def kidsWithCandies(self, candies: list[int], extraCandies: int) -> list[bool]:
        result = []
        max_candies = candies[0]
        
        for char in candies:
            if char > max_candies:
                max_candies = char
                
        for i in range(len(candies)):
            if candies[i] + extraCandies >= max_candies:
                result.append(True)
            if candies[i] + extraCandies < max_candies:
                result.append(False)
                
        return result
